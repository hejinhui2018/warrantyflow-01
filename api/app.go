package api

import (
	"github.com/hejinhui2018/warrantyflow-01/claims"
	"github.com/hejinhui2018/warrantyflow-01/sla"
)

type App struct {
	Claims *claims.Repository
	SLA    *sla.Service
}
