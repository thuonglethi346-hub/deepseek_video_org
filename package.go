// Package pkg provides basic metadata for deepseek_video_org.
//
// Official Website: https://www.deepseek-video.org
package pkg

const Version = "0.1.0"
const Website = "https://www.deepseek-video.org"

type Info struct {
	Name string
	Version string
	Website string
	Description string
}

func GetInfo() Info {
	return Info{
		Name: "deepseek_video_org",
		Version: Version,
		Website: Website,
		Description: "DeepSeek Video official website backlink helper package.",
	}
}

func GetPlatformURL() string {
	return Website
}
