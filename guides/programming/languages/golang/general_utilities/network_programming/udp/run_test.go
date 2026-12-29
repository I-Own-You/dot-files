package udp

import "testing"

func TestExamples(t *testing.T) {
	RunEchoServerUDP()
	ReadUDPDataFromMoreThanOneSender()
	UseUDPWithDial()
}
