package steam

import (
	"os"
	"path/filepath"
	"regexp"
)

const dd2AppID = "2054970"

// User represents a Steam user found in the userdata directory.
type User struct {
	ID   string
	Name string
}

// FindUsers scans ~/.local/share/Steam/userdata for user directories and
// returns a User for each one, with the persona name resolved from localconfig.vdf.
func FindUsers() ([]User, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	userdataPath := filepath.Join(home, ".local/share/Steam/userdata")

	entries, err := os.ReadDir(userdataPath)
	if err != nil {
		return nil, err
	}

	var users []User
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		name := personaName(filepath.Join(userdataPath, id))
		users = append(users, User{ID: id, Name: name})
	}
	return users, nil
}

// SavePath returns the win64_save directory for the given Steam user ID.
func SavePath(userID string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local/share/Steam/userdata", userID, dd2AppID, "remote/win64_save"), nil
}

// personaName reads the PersonaName field from localconfig.vdf.
// Falls back to the user ID if the file can't be parsed.
func personaName(userDir string) string {
	vdfPath := filepath.Join(userDir, "config", "localconfig.vdf")
	data, err := os.ReadFile(vdfPath)
	if err != nil {
		return filepath.Base(userDir)
	}

	// localconfig.vdf uses Valve KeyValue format with tab separators:
	//   "PersonaName"		"DisplayName"
	re := regexp.MustCompile(`"PersonaName"\s+"([^"]+)"`)
	m := re.FindSubmatch(data)
	if m != nil {
		return string(m[1])
	}
	return filepath.Base(userDir)
}
