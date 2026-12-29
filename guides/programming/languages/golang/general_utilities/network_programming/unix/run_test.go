package unix

import "testing"

func TestExamples(t *testing.T) {
	TestEchoServerUnix()
	TestEchoServerUnixDatagram()
	TestEchoServerUnixPacket()
}
