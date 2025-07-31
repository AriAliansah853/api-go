package config

import (
	"fmt"

	"github.com/casbin/casbin/v2"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
)

var Enforcer *casbin.Enforcer

func LoadCasbin() {
	a := fileadapter.NewAdapter("policies/casbin_policy.csv")
	e, err := casbin.NewEnforcer("policies/policy_model.conf", a)
	if err != nil {
		panic(err)
	}

	if err := e.LoadPolicy(); err != nil {
		panic(err)
	}

	//debug
	fmt.Println("Loaded policy:", e.GetPolicy())

	Enforcer = e
}
