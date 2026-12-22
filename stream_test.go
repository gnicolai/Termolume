package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"net/textproto"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func fake(c net.Conn, nals [][]byte) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	r := textproto.NewReader(bufio.NewReader(c))
	url := "rtsp://" + c.LocalAddr().String() + "/video"
	for {
		line, e := r.ReadLine()
		if e != nil {
			return
		}
		head, e := r.ReadMIMEHeader()
		if e != nil {
			return
		}
		var method string
		fmt.Sscan(line, &method)
		resp := "RTSP/1.0 200 OK\r\nCSeq: " + head.Get("Cseq") + "\r\n"
		switch method {
		case "OPTIONS":
			resp += "Public: OPTIONS, DESCRIBE, SETUP, PLAY, TEARDOWN\r\n"
		case "DESCRIBE":
			d := "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=Test\r\nc=IN IP4 127.0.0.1\r\nt=0 0\r\na=control:*\r\nm=video 0 RTP/AVP 96\r\na=rtpmap:96 H264/90000\r\na=fmtp:96 packetization-mode=1\r\na=control:trackID=0\r\n"
			fmt.Fprintf(c, "%sContent-Type: application/sdp\r\nContent-Base: %s/\r\nContent-Length: %d\r\n\r\n%s", resp, url, len(d), d)
			continue
		case "SETUP":
			resp += "Session: test1\r\nTransport: RTP/AVP/TCP;unicast;interleaved=0-1\r\n"
		case "PLAY":
			resp += "Session: test1\r\nRange: npt=0.000-\r\n"
		default:
			return
		}
		fmt.Fprint(c, resp+"\r\n")
		if method == "PLAY" {
			break
		}
	}
	seq := 0
	for i := 0; i < 55; i++ {
		for _, n := range nals {
			if len(n) == 0 {
				continue
			}
			seq++
			p := []byte{36, 0, 0, 0, 128, 96, 0, 0, 0, 0, 0, 0, 1, 2, 3, 4}
			if n[0]&31 == 5 {
				p[5] |= 128
			}
			binary.BigEndian.PutUint16(p[2:], uint16(12+len(n)))
			binary.BigEndian.PutUint16(p[6:], uint16(seq))
			binary.BigEndian.PutUint32(p[8:], uint32(3600*i))
			if _, e := c.Write(append(p, n...)); e != nil {
				return
			}
		}
		time.Sleep(time.Millisecond * 40)
	}
}
func TestReconnect(t *testing.T) {
	engine = "ffmpeg"
	folder = t.TempDir()
	data, e := exec.Command(engine, "-v", "error", "-f", "lavfi", "-i", "color=size=320x240", "-frames:v", "1", "-c:v", "libx264", "-tune", "zerolatency", "-threads", "1", "-f", "h264", "pipe:1").Output()
	if e != nil {
		t.Fatal(e)
	}
	parts := regexp.MustCompile("\x00\x00\x00?\x01").Split(string(data), -1)
	nals := [][]byte{}
	for _, p := range parts {
		nals = append(nals, []byte(p))
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	go func() {
		for i := 0; i < 2; i++ {
			c, e := l.Accept()
			if e != nil {
				return
			}
			fake(c, nals)
		}
	}()
	readyAt := time.Now().Add(300 * time.Millisecond)
	s := watchReady("rtsp://"+l.Addr().String()+"/video", func() bool { return time.Now().After(readyAt) })
	defer func() { s.cancel(); workers.Wait() }()
	end := time.Now().Add(18 * time.Second)
	var rec *recording
	path := filepath.Join(folder, "interrupted.mp4")
	for time.Now().Before(end) {
		if s.current() != nil {
			if rec == nil {
				rec = record(s, path)
			}
			if s.attempt.Load() >= 2 && rec != nil {
				select {
				case <-rec.done:
					if e := exec.Command("ffmpeg", "-v", "error", "-i", path, "-f", "null", "-").Run(); e != nil {
						t.Fatal(e)
					}
					t.Log("Recovered", s.count.Load())
					return
				default:
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("No recovery", s.count.Load(), s.attempt.Load())
}
