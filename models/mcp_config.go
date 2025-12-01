package models

import (
	"gorm.io/gorm"
)

const (
	MCPTransportStdio = "stdio"
	MCPTransportHTTP  = "http"
)

type MCPServerConfig struct {
	gorm.Model
	Name           string `json:"name" gorm:"not null;uniqueIndex"`
	Transport      string `json:"transport" gorm:"not null;default:stdio"`
	Command        string `json:"command"`
	Args           string `json:"args"`
	Env            string `json:"-"`
	URL            string `json:"url"`
	Headers        string `json:"-"`
	ConnectTimeout int    `json:"connect_timeout" gorm:"default:30"`
	Enabled        bool   `json:"enabled" gorm:"default:true"`

	Devices []Device `json:"devices,omitempty" gorm:"many2many:device_mcp_servers;"`
}

type DeviceMCPServer struct {
	DeviceID          uint `gorm:"primaryKey"`
	MCPServerConfigID uint `gorm:"primaryKey"`
}
