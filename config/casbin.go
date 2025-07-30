package config

import (
	"github.com/casbin/casbin/v2"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
)

var Enforcer *casbin.Enforcer

func LoadCasbin() {
	a := fileadapter.NewAdapter("policies/casbin_policy.csv")
	e, _ := casbin.NewEnforcer("policies/casbin_model.conf", a)
	Enforcer = e
}
