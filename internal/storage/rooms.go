package storage

import(
	"encoding/json"
	"os"
	"path/filepath"
)


type RoomData struct{
	Rooms []string `json: "rooms"`
}



func configPath() (string, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return "", err
    }

    dir := filepath.Join(home, ".linetty")

    if err := os.MkdirAll(dir, 0755); err != nil {
        return "", err
    }

    return filepath.Join(dir, "rooms.json"), nil
}

func SaveRooms(rooms []string) error {
    path, err := configPath()
    if err != nil {
        return err
    }

    data := RoomData{
        Rooms: rooms,
    }

    jsonData, err := json.MarshalIndent(data, "", "    ")
    if err != nil {
        return err
    }

    return os.WriteFile(path, jsonData, 0644)
}

func LoadRooms() ([]string,error){
	path,err := configPath()

	if err != nil{
		return nil,err
	}

	jsonData,err := os.ReadFile(path)
	if err != nil{
		if os.IsNotExist(err){
			return []string{"general","random","development"},nil
		}
		return nil,err
	}

	var data RoomData

	if err := json.Unmarshal(jsonData,&data);err != nil{
		return nil,err
	}

	return  data.Rooms,nil



}