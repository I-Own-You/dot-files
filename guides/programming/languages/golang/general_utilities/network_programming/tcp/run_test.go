package tcp

import "testing"

func TestExamples(t *testing.T) {
	ClientConnectToServer()
	AbortConnectionsByCancelContext()
	CancelMultipleDialersWithContext()
	ConnectionDeadline()
	HeartBeatExamplePinger()
	ProlongDeadlineUsingHeartBeat()
	ReadDataIntoFixBuffer()
	ReadDataIntoFixBufferUsingScanner()
	ProxyDataBetweenConnectionRealExample()
	MonitorNetworkConnection()
}
