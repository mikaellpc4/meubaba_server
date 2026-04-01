package replayManager

func Init(baseUrl string) *ReplayClient {
	return NewReplayClient(baseUrl)
}
