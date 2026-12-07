package diff

import (
	"testing"

	"metascope/internal/model"
)

func TestCompare(t *testing.T) {
	a := &model.MediaMetadata{
		FileName: "a.jpg",
		Groups: []model.MetadataGroup{
			{
				ID:   "exif",
				Name: "EXIF",
				Entries: []model.MetadataEntry{
					{Key: "Model", Value: "A7M4"},
					{Key: "Software", Value: "Lightroom"},
					{Key: "GPSLatitude", Value: "31.23"},
				},
			},
		},
	}
	b := &model.MediaMetadata{
		FileName: "b.jpg",
		Groups: []model.MetadataGroup{
			{
				ID:   "exif",
				Name: "EXIF",
				Entries: []model.MetadataEntry{
					{Key: "Model", Value: "A7M4"},
					{Key: "Software", Value: "Photoshop"},
					{Key: "Copyright", Value: "Alice"},
				},
			},
		},
	}

	res := Compare([]*model.MediaMetadata{a, b}, true)
	if res.SameCount != 1 || res.ModifiedCount != 1 || res.RemovedCount != 1 || res.AddedCount != 1 {
		t.Fatalf("unexpected counts: same=%d mod=%d rem=%d add=%d",
			res.SameCount, res.ModifiedCount, res.RemovedCount, res.AddedCount)
	}
}
