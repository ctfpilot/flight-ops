package lib

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/validation"
)

// Generate Deployment ID, which is a unique identifier for a specific execution of a flight.
// Based on the same owner, terminal and flight plan, this ID will be identical for the same flight plan execution, but different for different owners, terminals, or flight plans.
func (d *Dispatcher) generateDeploymentID(flightPlan string) (string, error) {
	base := flightPlan + "-" + d.Owner + "-" + d.Terminal + "-" + d.Namespace
	encryptionKey := []byte(d.serverSecret)

	encrypter := hmac.New(sha256.New, encryptionKey)
	_, err := encrypter.Write([]byte(base))
	if err != nil {
		return "", err
	}

	encrypted := encrypter.Sum(nil)

	randLength := 8
	randPart := encrypted[:randLength]

	// Limit size of deployment id to increase readability and avoid issues with Kubernetes resource name length limits.
	if len(flightPlan) > 16 {
		flightPlan = flightPlan[:16]
		flightPlan = strings.TrimRight(flightPlan, "-")
	}
	// Limit size of terminal to increase readability and avoid issues with Kubernetes resource name length limits.
	var terminal = d.Terminal
	if len(terminal) > 8 {
		terminal = terminal[:8]
		terminal = strings.TrimRight(terminal, "-")
	}

	deploymentID := fmt.Sprintf("%s-%x-%s", flightPlan, randPart, terminal)
	if len(deploymentID) > 42 {
		return "", fmt.Errorf("generated deployment ID '%s' exceeds maximum length of 42 characters", deploymentID)
	}

	return deploymentID, nil
}

// ValidK8sName checks if the provided name is a valid Kubernetes resource name.
func ValidK8sName(name string) bool {
	errs := validation.NameIsDNSSubdomain(name, false)
	return len(errs) == 0
}
