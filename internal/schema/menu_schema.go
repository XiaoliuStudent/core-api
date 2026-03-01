package schema

type MenuReq struct {
	ID     int       `json:"id"`
	Name   string    `json:"name"`
	Father int       `json:"father"`
	Index  int       `json:"index"`
	Level  int       `json:"level"`
	Path   string    `json:"path"`
	Type   int       `json:"type"`
	Icon   string    `json:"icon" `
	Menus  []MenuReq `json:"menus"`
	Status int       `json:"status"`
}
