package docstore

import "fmt"

const (
	docPrefix      = "doc"
	metaSuffix     = "meta"
	versionPrefix  = "v"
	timelinePrefix = "timeline/tx"
)

func MetaKey(docID string) string {
	return fmt.Sprintf("%s/%s/%s", docPrefix, docID, metaSuffix)
}

func VersionKey(docID string, rev uint64) string {
	return fmt.Sprintf("%s/%s/%s/%020d", docPrefix, docID, versionPrefix, rev)
}

func VersionKeyStr(docID, revStr string) string {
	return fmt.Sprintf("%s/%s/%s/%s", docPrefix, docID, versionPrefix, revStr)
}

func TimelineKey(timestamp int64, docID, revStr string) string {
	return fmt.Sprintf("%s/%d/%s/%s", timelinePrefix, timestamp, docID, revStr)
}

func VersionScanRange(docID string) (start, end string) {
	prefix := fmt.Sprintf("%s/%s/%s/", docPrefix, docID, versionPrefix)
	return prefix, prefix + "~"
}
