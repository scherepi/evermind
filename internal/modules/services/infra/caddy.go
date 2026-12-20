package infra

import (
	"encoding/json"
	"os"
	"uuid"
	"syscall"
	"net"

	"github.com/scherepi/evermind/internal/modules/services"
	
)

// implements ExternalService

type CaddyService struct {
	ServiceID uuid.UUID
	Status services.ServiceStatus
	CaddyPort int // the port for the Caddy admin interface
	subdomainMap map[string]int // the map of subdomains to ports!
}

func (cs CaddyService) GetStatus() services.ServiceStatus {
	return cs.Status;
}

func (cs CaddyService) GetServiceID() uuid.UUID {

}

func (cs CaddyService) GetConn() net.Conn {
	// first step, query systemd to ask whether caddy is up
	
}