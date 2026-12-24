package services

import (
	"uuid"
	"net"
)
``
type ServiceManager struct {
	LoadedModules []Service; // an array of all the modules this ServiceManager currently has loaded
}



type ServiceStatus int;

const (
	
)

type Service interface {
	GetStatus() ServiceStatus
	GetServiceID() uuid.UUID
	Start() bool
	Suspend() bool
	Stop() bool
}

type ExternalService interface {
	GetStatus() ServiceStatus
	GetServiceID() uuid.UUID
	GetConn() net.Conn // returns a reference to whatever we should use to connect to this service - either a Unix socket or a TCP socket
	Start() bool
	Suspend() bool
	Stop() bool
}
/*
TODO: make a smart ServiceConnector wrapper class that supersedes and manages net.Conn
type ServiceConnector struct {

}
*/ 
