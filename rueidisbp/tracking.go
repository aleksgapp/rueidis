package rueidisbp

// GenerateClientTrackingBroadcastOptions is a helper method to generate client tracing options for broadcast mode.
// In broadcast (bcast) mode, invalidation messages are reported for all the prefixes specified, regardless
// of the keys requested by the connection.
// If key prefixes are supplied, they are registered to redis, so that notifications will be provided only for keys
// starting with the prefix.
// If no key prefixes are supplied, notification for all the keys will be reported (BCAST w/o PREFIX).
func GenerateClientTrackingBroadcastOptions(keyPrefixes []string) []string {
	opts := make([]string, 0, 1+(len(keyPrefixes)*2))

	for _, prefix := range keyPrefixes {
		opts = append(opts, "PREFIX", prefix)
	}
	opts = append(opts, "BCAST")

	return opts
}
