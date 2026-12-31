package lib

import (
	"strings"
	"testing"
)

// nolint:gocyclo
func TestGenerateDeploymentID(t *testing.T) {
	// Create a mock Dispatcher
	dispatcher := &Dispatcher{
		Owner:        defaultOwner1,
		Terminal:     defaultTerminal1,
		Namespace:    defaultNamespace,
		serverSecret: defaultSecret1,
	}

	t.Run("deployment id starts with flight plan name", func(t *testing.T) {
		flightPlan := defaultFlight1
		deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if !strings.HasPrefix(deploymentID, flightPlan) {
			t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan, deploymentID)
		}
	})

	t.Run("deployment id is consistent for same inputs", func(t *testing.T) {
		flightPlan := defaultFlight1
		deploymentID1, err := dispatcher.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 != deploymentID2 {
			t.Errorf("Expected consistent deployment IDs, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("deployment id is different for different flight plans", func(t *testing.T) {
		flightPlan1 := defaultPlan1
		flightPlan2 := defaultPlan2
		deploymentID1, err := dispatcher.generateDeploymentID(flightPlan1)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher.generateDeploymentID(flightPlan2)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 == deploymentID2 {
			t.Errorf("Expected different deployment IDs for different flight plans, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("deployment id is different for different owners", func(t *testing.T) {
		dispatcher1 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal1,
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret1,
		}
		dispatcher2 := &Dispatcher{
			Owner:        defaultOwner2,
			Terminal:     defaultTerminal1,
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret1,
		}
		flightPlan := defaultFlight1
		deploymentID1, err := dispatcher1.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher2.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 == deploymentID2 {
			t.Errorf("Expected different deployment IDs for different owners, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("deployment id is different for different terminals", func(t *testing.T) {
		dispatcher1 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal2,
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret1,
		}
		dispatcher2 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     "test-terminal-2",
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret1,
		}
		flightPlan := defaultFlight1
		deploymentID1, err := dispatcher1.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher2.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 == deploymentID2 {
			t.Errorf("Expected different deployment IDs for different terminals, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("deployment id is different for different namespaces", func(t *testing.T) {
		dispatcher1 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal1,
			Namespace:    "test-namespace-1",
			serverSecret: defaultSecret1,
		}
		dispatcher2 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal1,
			Namespace:    "test-namespace-2",
			serverSecret: defaultSecret1,
		}
		flightPlan := defaultFlight1
		deploymentID1, err := dispatcher1.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher2.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 == deploymentID2 {
			t.Errorf("Expected different deployment IDs for different namespaces, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("deployment id is different for different server secrets", func(t *testing.T) {
		dispatcher1 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal1,
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret1,
		}
		dispatcher2 := &Dispatcher{
			Owner:        defaultOwner1,
			Terminal:     defaultTerminal1,
			Namespace:    defaultNamespace,
			serverSecret: defaultSecret2,
		}
		flightPlan := defaultFlight1
		deploymentID1, err := dispatcher1.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		deploymentID2, err := dispatcher2.generateDeploymentID(flightPlan)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if deploymentID1 == deploymentID2 {
			t.Errorf("Expected different deployment IDs for different server secrets, got %s and %s", deploymentID1, deploymentID2)
		}
	})

	t.Run("size limit", func(t *testing.T) {
		t.Run("flight plan name", func(t *testing.T) {
			t.Run("exceeds 16 characters", func(t *testing.T) {
				flightPlan := strings.Repeat("a", 17) // 17 characters long flight plan name (exceeds the 16 character limit)
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if strings.HasPrefix(deploymentID, flightPlan) {
					t.Errorf("Expected deployment ID to not start with the full %s, got %s", flightPlan, deploymentID)
				}
				if !strings.HasPrefix(deploymentID, flightPlan[:16]) {
					t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan, deploymentID)
				}
			})
			t.Run("is exactly 16 characters", func(t *testing.T) {
				flightPlan := strings.Repeat("a", 16) // 16 characters long flight plan name (exactly the limit)
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if !strings.HasPrefix(deploymentID, flightPlan) {
					t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan, deploymentID)
				}
			})
			t.Run("is less than 16 characters", func(t *testing.T) {
				flightPlan := strings.Repeat("a", 15) // 15 characters long flight plan name (less than the limit)
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if !strings.HasPrefix(deploymentID, flightPlan) {
					t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan, deploymentID)
				}
			})
			t.Run("cut at trailing dash", func(t *testing.T) {
				flightPlan := strings.Repeat("a", 15) + "-" + strings.Repeat("b", 10) // 15 characters long flight plan name followed by a dash and 10 more characters
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if strings.HasPrefix(deploymentID, flightPlan) {
					t.Errorf("Expected deployment ID to not start with the full %s, got %s", flightPlan, deploymentID)
				}
				if !strings.HasPrefix(deploymentID, flightPlan[:15]) {
					t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan[:15], deploymentID)
				}
				// Validate that no double dashes are present in the deployment ID after truncation
				if strings.Contains(deploymentID, "--") {
					t.Errorf("Expected deployment ID to not contain double dashes, got %s", deploymentID)
				}
			})
		})
		t.Run("terminal name", func(t *testing.T) {
			t.Run("exceeds 8 characters", func(t *testing.T) {
				dispatcher.Terminal = strings.Repeat("t", 9) // 9 characters long terminal name (exceeds the 8 character limit)
				flightPlan := defaultFlight1
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if strings.HasSuffix(deploymentID, dispatcher.Terminal) {
					t.Errorf("Expected deployment ID to not end with the full %s, got %s", dispatcher.Terminal, deploymentID)
				}
				if !strings.HasSuffix(deploymentID, dispatcher.Terminal[:8]) {
					t.Errorf("Expected deployment ID to end with %s, got %s", dispatcher.Terminal[:8], deploymentID)
				}
			})
			t.Run("is exactly 8 characters", func(t *testing.T) {
				dispatcher.Terminal = strings.Repeat("t", 8) // 8 characters long terminal name (exactly the limit)
				flightPlan := defaultFlight1
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if !strings.HasSuffix(deploymentID, dispatcher.Terminal) {
					t.Errorf("Expected deployment ID to end with %s, got %s", dispatcher.Terminal, deploymentID)
				}
			})
			t.Run("is less than 8 characters", func(t *testing.T) {
				dispatcher.Terminal = strings.Repeat("t", 7) // 7 characters long terminal name (less than the limit)
				flightPlan := defaultFlight1
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if !strings.HasSuffix(deploymentID, dispatcher.Terminal) {
					t.Errorf("Expected deployment ID to end with %s, got %s", dispatcher.Terminal, deploymentID)
				}
			})
			t.Run("cut at trailing dash", func(t *testing.T) {
				dispatcher.Terminal = strings.Repeat("t", 7) + "-" + strings.Repeat("u", 5) // 7 characters long terminal name followed by a dash and 5 more characters
				flightPlan := defaultFlight1
				deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				if strings.HasSuffix(deploymentID, dispatcher.Terminal) {
					t.Errorf("Expected deployment ID to not end with the full %s, got %s", dispatcher.Terminal, deploymentID)
				}
				if !strings.HasSuffix(deploymentID, dispatcher.Terminal[:7]) {
					t.Errorf("Expected deployment ID to end with %s, got %s", dispatcher.Terminal[:7], deploymentID)
				}
				// Validate that it does not end with a dash after truncation
				if strings.HasSuffix(deploymentID, "-") {
					t.Errorf("Expected deployment ID to not end with a dash, got %s", deploymentID)
				}
			})
		})

		t.Run("long flight plan and terminal names", func(t *testing.T) {
			dispatcher.Terminal = strings.Repeat("t", 64) // 64 characters long terminal name (exceeds the 8 character limit)
			flightPlan := strings.Repeat("f", 64)         // 64 characters long flight plan name (exceeds the 16 character limit)
			deploymentID, err := dispatcher.generateDeploymentID(flightPlan)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if strings.HasPrefix(deploymentID, flightPlan) {
				t.Errorf("Expected deployment ID to not start with the full %s, got %s", flightPlan, deploymentID)
			}
			if !strings.HasPrefix(deploymentID, flightPlan[:16]) {
				t.Errorf("Expected deployment ID to start with %s, got %s", flightPlan[:16], deploymentID)
			}

			if strings.HasSuffix(deploymentID, dispatcher.Terminal) {
				t.Errorf("Expected deployment ID to not end with the full %s, got %s", dispatcher.Terminal, deploymentID)
			}
			if !strings.HasSuffix(deploymentID, dispatcher.Terminal[:8]) {
				t.Errorf("Expected deployment ID to end with %s, got %s", dispatcher.Terminal[:8], deploymentID)
			}
		})
	})

}
