/*
 * Copyright 2026 Hewlett Packard Enterprise Development LP
 * Other additional copyright holders may be indicated within.
 *
 * The entirety of this work is licensed under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 *
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package nvme

import (
	"strings"
	"testing"

	"github.com/go-logr/logr/funcr"

	event "github.com/NearNodeFlash/nnf-ec/pkg/manager-event"
	sf "github.com/NearNodeFlash/nnf-ec/pkg/rfsf/pkg/models"
)

func TestNotifyLogsStateChange(t *testing.T) {
	if err := event.EventManager.Initialize(); err != nil {
		t.Fatal(err)
	}

	var lines []string
	log := funcr.New(func(_, args string) { lines = append(lines, args) }, funcr.Options{})

	s := &Storage{id: "12", slot: 2, state: sf.ENABLED_RST, log: log}

	s.notify(sf.UNAVAILABLE_OFFLINE_RST)

	if s.state != sf.UNAVAILABLE_OFFLINE_RST {
		t.Fatalf("state = %q, want %q", s.state, sf.UNAVAILABLE_OFFLINE_RST)
	}
	if len(lines) != 1 {
		t.Fatalf("logged %d lines on a state change, want 1: %q", len(lines), lines)
	}
	for _, want := range []string{"Storage state changed", string(sf.ENABLED_RST), string(sf.UNAVAILABLE_OFFLINE_RST)} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("log line %q does not contain %q", lines[0], want)
		}
	}

	s.notify(sf.UNAVAILABLE_OFFLINE_RST)

	if len(lines) != 1 {
		t.Errorf("logged %d lines after a repeated state, want 1: %q", len(lines), lines)
	}
}
