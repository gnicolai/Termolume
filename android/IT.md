# Termolume per Android · 0.6.1 alpha

[Scarica l’APK](https://termolume.giulionicolai.chatgpt.site/android-061) · [SHA-256](SHA256.txt) · [English](README.md)

Per Android 10 o successivo su dispositivi ARM64. L’interfaccia è in italiano. Questa versione usa l’indirizzo RTSP del Guide TE425S APEX. La compatibilità con altri modelli è da verificare.

**[Guarda la prova su Android · 14 s](https://termolume.giulionicolai.chatgpt.site/#video)** · [MP4](https://termolume.giulionicolai.chatgpt.site/termolume-android.mp4)

Due persone si allontanano dal visore. Al cambio di palette da Rosso caldo a Ferro si vedono anche i limiti del rilevamento, con riquadri che a volte si sovrappongono o cambiano ID.

<a href="../docs/android-live.jpg"><img src="../docs/android-live.jpg" alt="Termolume Android · 1×" width="225"></a> <a href="../docs/android-zoom.jpg"><img src="../docs/android-zoom.jpg" alt="Termolume Android · 2×" width="225"></a>

## Prima della diretta

1. Con Internet disponibile apri la pagina di download in Chrome. Attendi **File verificato** e tocca **Scarica APK**. Per aggiornare la 0.6 installa sopra la versione esistente.
2. **Casa** è incluso. Se ti interessa la fauna selvatica, apri **AI → Fauna** e scarica MegaDetector. Per i suggerimenti di specie puoi aggiungere SpeciesNet (224 MB). Prova **Test SpeciesNet** a diretta ferma. Il test verifica che il modello funzioni sul telefono.
3. Chiudi TargetIR. Attiva l’hotspot sul visore, apri le impostazioni Wi-Fi dal telefono e collegati alla sua rete. Mantieni la connessione anche senza Internet. Torna a Termolume e tocca **Connetti**. La connessione automatica richiede che il telefono sia già sulla rete del visore.

## Durante la diretta

- Tocca il video per nascondere o mostrare i comandi. Ruota il telefono per spostarli a destra. **App → Riempi schermo** può tagliare i bordi dell’anteprima.
- I sei campioni di colore cambiano la palette del visore. In **Visore** puoi regolare anche luminosità, contrasto e zoom. Il corallo indica l’ultimo comando accettato.
- Il pulsante bianco salva una foto PNG. Quello rosso registra un MP4 senza audio. Tocca il timer per fermarlo. I file si trovano in Pictures/Termolume e Movies/Termolume. Tieni l’app in primo piano.
- In **AI** attiva **Rilevamento in diretta**. Casa distingue persona, cane e gatto. Fauna distingue animale, persona e veicolo. I nomi con un punto interrogativo sono ipotesi. La posa, la distanza e la palette possono ingannare i modelli. Puoi includere i riquadri nelle foto e nei video.
- Se il video scatta, prova ad aumentare il buffer da 25 a 50 o 80 ms in **App**. Il valore è il buffer configurato. La latenza totale dipende anche dal visore e dalla rete.
