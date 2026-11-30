//go:build unix

package gamelaunch

func PlayerVersions() []PlayerVersion {
	return []PlayerVersion{}
}

func CheckPlayerPath(string) (string, bool, error) {
	return "", false, &ClientError{Message: "Custom Roblox Player paths are only available on Windows."}
}
