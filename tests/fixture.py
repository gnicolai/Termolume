# SPDX-License-Identifier: GPL-3.0-only
"""Test-only constant output TFLite graph. Never used as production weights."""
import sys
import flatbuffers
import numpy as np
import tflite as t

b = flatbuffers.Builder(2048)


def vec(items):
    b.StartVector(4, len(items), 4)
    for it in reversed(items):
        b.PrependUOffsetTRelative(it)
    return b.EndVector()


def tensor(shape, idx):
    dim = b.CreateNumpyVector(np.array(shape, np.int32))
    name = b.CreateString("out" if idx else "input")
    t.TensorStart(b)
    t.TensorAddShape(b, dim)
    t.TensorAddName(b, name)
    t.TensorAddType(b, t.TensorType.FLOAT32)
    t.TensorAddBuffer(b, idx)
    return t.TensorEnd(b)


a = np.zeros((1, 8, 8400), np.float32)
a[0, :, 0] = [320, 320, 256, 320, .1, .1, .2, .89]
a[0, :, 1] = [321, 322, 256, 320, .1, .1, .2, .71]
a[0, :, 2] = [100, 100, 80, 80, .2, .1, .53, .05]
data = b.CreateByteVector(a.tobytes())
t.BufferStart(b)
empty = t.BufferEnd(b)
t.BufferStart(b)
t.BufferAddData(b, data)
buffers = vec([empty, t.BufferEnd(b)])
tensors = vec([tensor([1, 640, 640, 3], 0), tensor(a.shape, 1)])
inputs = b.CreateNumpyVector(np.array([0], np.int32))
outputs = b.CreateNumpyVector(np.array([1], np.int32))
t.SubGraphStart(b)
t.SubGraphAddTensors(b, tensors)
t.SubGraphAddInputs(b, inputs)
t.SubGraphAddOutputs(b, outputs)
sg = vec([t.SubGraphEnd(b)])
t.ModelStart(b)
t.ModelAddVersion(b, 3)
t.ModelAddSubgraphs(b, sg)
t.ModelAddBuffers(b, buffers)
b.Finish(t.ModelEnd(b), file_identifier=b"TFL3")
with open(sys.argv[1], "xb") as file:
    file.write(b.Output())
