// SPDX-License-Identifier: Apache-2.0
/*
Copyright (C) 2023 The Falco Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package redis

import (
	"fmt"
	"net"
	"time"

	"github.com/falcosecurity/falcosidekick-ui/configuration"
	"github.com/redis/go-redis/v9"
)

var client *redis.Client

// CreateClient creates a new redis.Client in the redis package scope.
func CreateClient() *redis.Client {
	client = newClient(configuration.GetConfiguration())
	return client
}

func newClient(config *configuration.Configuration) *redis.Client {
	// Validate the host:port address
	host, port, err := net.SplitHostPort(config.RedisServer)
	if err != nil {
		port = "6379"
	}
	if host == "" {
		host = "localhost"
	}
	serverAddress := net.JoinHostPort(host, port)

	return redis.NewClient(&redis.Options{
		Addr:        serverAddress,
		Username:    config.RedisUsername,
		Password:    config.RedisPassword,
		ReadTimeout: 30 * time.Second,
		// Search returns a flat list of document IDs and fields under RESP2.
		Protocol: 2,
	})
}

// GetClient returns an existing redis.Client or an error if the client
// hasn't yet been created.
func GetClient() (*redis.Client, error) {
	if client == nil {
		return nil, fmt.Errorf("could not retrieve redis.Client")
	}
	return client, nil
}
