package database

import "database/sql"

type Models struct {
	Users    UserModel
	Events   EventModel
	Attendes AttendeeModel
}

func NewModels(sqlDb *sql.DB) Models {
	return Models{
		Users:    UserModel{DB: sqlDb},
		Events:   EventModel{DB: sqlDb},
		Attendes: AttendeeModel{DB: sqlDb},
	} 
}
