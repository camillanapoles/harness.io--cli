// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package server

import "github.com/harness/cli/v3/pkg/registry"

// Workflow handler IDs, referenced by server.spec.yaml.
const (
	startHandlerID  = "server_start"
	stopHandlerID   = "server_stop"
	statusHandlerID = "server_status"
	logsHandlerID   = "server_logs"
)

// ModuleInit registers the local Harness Open Source server lifecycle workflows.
// Commands are declared in server.spec.yaml.
func ModuleInit(reg registry.ModuleRegistrar) {
	reg.RegisterWorkflow(startHandlerID, startServerHandler)
	reg.RegisterWorkflow(stopHandlerID, stopServerHandler)
	reg.RegisterWorkflow(statusHandlerID, statusServerHandler)
	reg.RegisterWorkflow(logsHandlerID, logsServerHandler)
}
