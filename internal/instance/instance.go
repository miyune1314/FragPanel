package instance

import "time"

// Instance contains the persisted configuration and current process state.
type Instance struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Dir          string     `json:"dir"`
	Executable   string     `json:"executable"`
	Args         []string   `json:"args"`
	Port         int        `json:"port"`
	RCONPassword string     `json:"rconPassword"`
	GSLT         string     `json:"gslt"`
	SteamCMDPath string     `json:"steamcmdPath"`
	Status       string     `json:"status"`
	PID          int        `json:"pid"`
	StartedAt    *time.Time `json:"startedAt"`
	Players      *int       `json:"players"`
	MaxPlayers   *int       `json:"maxPlayers"`
	Map          *string    `json:"map"`
}

// Response is the public API representation of an instance.
type Response struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Dir             string     `json:"dir"`
	Executable      string     `json:"executable"`
	Args            []string   `json:"args"`
	Port            int        `json:"port"`
	RCONPassword    string     `json:"rconPassword"`
	HasRCONPassword bool       `json:"hasRconPassword"`
	GSLT            string     `json:"gslt"`
	SteamCMDPath    string     `json:"steamcmdPath"`
	Status          string     `json:"status"`
	PID             int        `json:"pid"`
	StartedAt       *time.Time `json:"startedAt"`
	Players         *int       `json:"players"`
	MaxPlayers      *int       `json:"maxPlayers"`
	Map             *string    `json:"map"`
}

func (i Instance) Public() Response {
	args := append([]string{}, i.Args...)
	return Response{
		ID: i.ID, Name: i.Name, Dir: i.Dir, Executable: i.Executable,
		Args: args, Port: i.Port, HasRCONPassword: i.RCONPassword != "",
		GSLT: i.GSLT, SteamCMDPath: i.SteamCMDPath, Status: i.Status,
		PID: i.PID, StartedAt: i.StartedAt, Players: i.Players,
		MaxPlayers: i.MaxPlayers, Map: i.Map,
	}
}

func Normalize(i *Instance) {
	if i.Args == nil {
		i.Args = []string{}
	}
	if i.Port == 0 {
		i.Port = 27015
	}
	if i.SteamCMDPath == "" {
		i.SteamCMDPath = "steamcmd"
	}
	if i.Status == "" {
		i.Status = "stopped"
	}
}
