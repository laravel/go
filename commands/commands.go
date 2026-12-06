package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&MigrateRollback{},
	&MigrateReset{},
	&MigrateRefresh{},
	&DBWipe{},
	&MakeModel{},
	&MakeHandler{},
	&MakeRequest{},
	&MakeResource{},
	&MakeAPI{},
	&MakeSeeder{},
	&MakeFactory{},
}
