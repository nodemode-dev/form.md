package speech

import "runtime"

const releases = "https://github.com/k2-fsa/sherpa-onnx/releases/download/"
const version = "v1.13.8"

type asset struct {
	Path   string
	SHA256 string
	Size   int64
	Keep   map[string]string
}

type Model struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Licence   string `json:"licence"`
	Installed bool   `json:"installed"`
	Chosen    bool   `json:"chosen"`
	asset     asset
}

func program(kind, sum string, size int64) asset {
	return asset{Path: version + "/sherpa-onnx-" + version + "-" + kind + ".tar.bz2", SHA256: sum, Size: size}
}

var programs = map[string]asset{
	"linux/amd64":   program("linux-x64-shared", "c0bdb7907d3a74bba1d55d22bf4d9fa75586cf1530614ebe88a27b9118e015c4", 28156791),
	"linux/arm64":   program("linux-aarch64-shared-cpu", "4e3734f82bc1379fd91f219f5869c7e9d03b7a4f7561907d8abca4849c51a789", 28091778),
	"darwin/arm64":  program("osx-arm64-shared", "b10e5c7e2c30ea03de9c442655d14860d9edc475c6251d58a8f5f06e913a1d56", 20314448),
	"darwin/amd64":  program("osx-x64-shared", "54aad64acee9d2d596535a6080d6f22602a720af5460e1d50461b1e1b06bee40", 22846038),
	"windows/amd64": program("win-x64-shared-MT-Release", "6dffdc715a4465b989446a6105265d2cb345e7101591a17d35534b6758f6e8df", 24805859),
	"windows/arm64": program("win-arm64-shared-MT-Release", "455ea18dc44aea188b4f7976037dea3d77e3f8d7afe0760f34244a7a0db53c4c", 23341583),
}

var shared = []asset{
	{Path: "asr-models/silero_vad.onnx", SHA256: "9e2449e1087496d8d4caba907f23e0bd3f78d91fa552479bb9c23ac09cbb1fd6", Size: 643854, Keep: map[string]string{"": "vad.onnx"}},
	{Path: "speaker-segmentation-models/sherpa-onnx-pyannote-segmentation-3-0.tar.bz2", SHA256: "24615ee884c897d9d2ba09bb4d30da6bb1b15e685065962db5b02e76e4996488", Size: 6958444, Keep: map[string]string{"model.onnx": "turns.onnx", "LICENSE": "turns-LICENSE"}},
	{Path: "speaker-recongition-models/wespeaker_en_voxceleb_resnet34_LM.onnx", SHA256: "ce2c5db3fb2c438f1d58de35577c951bc27ea0d41ef74968de4a480a1a59e39b", Size: 26530589, Keep: map[string]string{"": "voices.onnx"}},
}

func whisper(id, name, sum string, size int64) Model {
	return Model{ID: id, Name: name, Size: size, Licence: "MIT", asset: asset{Path: "asr-models/sherpa-onnx-whisper-" + id + ".tar.bz2", SHA256: sum, Size: size, Keep: map[string]string{
		id + "-encoder.int8.onnx": id + "-encoder.onnx", id + "-decoder.int8.onnx": id + "-decoder.onnx", id + "-tokens.txt": id + "-tokens.txt"}}}
}

var models = []Model{
	whisper("base", "Whisper base", "911b2083efd7c0dca2ac3b358b75222660dc09fb716d64fbfc417ba6c99ff3de", 207557382),
	whisper("small", "Whisper small", "486a46afbb7ba798507190ffe02fea2dd726049af212e774537efac6afb210a6", 639387718),
}

func here() (asset, bool) {
	a, ok := programs[runtime.GOOS+"/"+runtime.GOARCH]
	return a, ok
}
