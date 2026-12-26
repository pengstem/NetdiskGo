//go:build netdiskgo_release

package app

type demoServer interface {
	Close()
	Data(string) []byte
}

func devEnv(string) string       { return "" }
func (*App) bootDemo() bool      { return false }
func (*relayState) addDemoDisk() {}
