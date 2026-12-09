//go:build !windows

package ble

import "example.com/petit-planet-suite/internal/model"

type Controller struct{}

func NewController(func(State)) *Controller { return &Controller{} }
func (*Controller) StartScan() error        { return nil }
func (*Controller) StopScan() error         { return nil }
func (*Controller) Connect(string) error    { return nil }
func (*Controller) Disconnect() error       { return nil }
func (*Controller) Snapshot() (string, []model.BLEDevice) {
	return "当前平台不支持蓝牙直连", nil
}
func (*Controller) StatusSnapshot() StatusSnapshot {
	return StatusSnapshot{Status: "当前平台不支持蓝牙直连"}
}
func (*Controller) LatestState() State { return State{} }
