/*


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

package scope

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	"github.com/pkg/errors"
	infrav1beta1 "github.com/sidero-community/cluster-api-provider-omni/api/v1beta1"
	infrautil "github.com/sidero-community/cluster-api-provider-omni/pkg/util"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/pointer"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/cluster-api/controllers/clustercache"
	capierrors "sigs.k8s.io/cluster-api/errors"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/conditions"
	"sigs.k8s.io/cluster-api/util/patch"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// MachineScopeParams defines the input parameters used to create a new Scope.
type MachineScopeParams struct {
	Client         client.Client
	Logger         logr.Logger
	Cluster        *clusterv1.Cluster
	ClusterScope   *ClusterScope
	Machine        *clusterv1.Machine
	OmniMachine    *infrav1beta1.OmniMachine
	ControllerName string

	Tracker clustercache.ClusterCache
}

// MachineScope defines the basic context for an actuator to operate upon.
type MachineScope struct {
	logr.Logger
	client      client.Client
	patchHelper *patch.Helper

	Cluster      *clusterv1.Cluster
	ClusterScope *ClusterScope

	Machine     *clusterv1.Machine
	OmniMachine *infrav1beta1.OmniMachine

	controllerName string
	tracker        clustercache.ClusterCache
}

// NewMachineScope creates a new Scope from the supplied parameters.
// This is meant to be called for each reconcile iteration.
func NewMachineScope(params MachineScopeParams) (*MachineScope, error) {

	helper, err := patch.NewHelper(params.OmniMachine, params.Client)
	if err != nil {
		return nil, errors.Wrap(err, "failed to init patch helper")
	}
	return &MachineScope{
		Logger:         params.Logger,
		Machine:        params.Machine,
		OmniMachine:    params.OmniMachine,
		Cluster:        params.Cluster,
		ClusterScope:   params.ClusterScope,
		patchHelper:    helper,
		client:         params.Client,
		tracker:        params.Tracker,
		controllerName: params.ControllerName,
	}, nil
}

// PatchObject persists the machine configuration and status.
func (m *MachineScope) PatchObject() error {

	applicableConditions := []clusterv1.ConditionType{
		infrav1beta1.MachineDeployedCondition,
	}

	if m.IsControlPlane() {
		applicableConditions = append(applicableConditions, infrav1beta1.DNSAttachedCondition)
	}
	// Always update the readyCondition by summarizing the state of other conditions.
	// A step counter is added to represent progress during the provisioning process (instead we are hiding it during the deletion process).
	conditions.SetSummary(m.OmniMachine,
		conditions.WithConditions(applicableConditions...),
		conditions.WithStepCounterIf(m.OmniMachine.ObjectMeta.DeletionTimestamp.IsZero()),
	)

	// Patch the object, ignoring conflicts on the conditions owned by this controller.
	return m.patchHelper.Patch(
		context.TODO(),
		m.OmniMachine,
		patch.WithOwnedConditions{Conditions: []clusterv1.ConditionType{
			clusterv1.ReadyCondition,
			infrav1beta1.MachineDeployedCondition,
		}},
	)
}

// Close closes the current scope persisting the cluster configuration and status.
func (m *MachineScope) Close() error {
	return m.PatchObject()
}

// SetAddresses sets the MAAS Machine address status.
func (m *MachineScope) SetAddresses(addrs []clusterv1.MachineAddress) {
	m.OmniMachine.Status.Addresses = addrs
}

// SetReady sets the OmniMachine Ready Status
func (m *MachineScope) SetReady() {
	m.OmniMachine.Status.Ready = true
}

// IsReady gets OmniMachine Ready Status
func (m *MachineScope) IsReady() bool {
	return m.OmniMachine.Status.Ready
}

// SetNotReady sets the OmniMachine Ready Status to false
func (m *MachineScope) SetNotReady() {
	m.OmniMachine.Status.Ready = false
}

// SetFailureMessage sets the OmniMachine status failure message.
func (m *MachineScope) SetFailureMessage(v error) {
	m.OmniMachine.Status.FailureMessage = pointer.StringPtr(v.Error())
}

// SetFailureReason sets the OmniMachine status failure reason.
func (m *MachineScope) SetFailureReason(v capierrors.MachineStatusError) {
	m.OmniMachine.Status.FailureReason = &v
}

// IsControlPlane returns true if the machine is a control plane.
func (m *MachineScope) IsControlPlane() bool {
	return util.IsControlPlaneMachine(m.Machine)
}

// Role returns the machine role from the labels.
func (m *MachineScope) Role() string {
	if util.IsControlPlaneMachine(m.Machine) {
		return "control-plane"
	}
	return "node"
}

// GetInstanceID returns the OmniMachine instance id by parsing Spec.ProviderID.
func (m *MachineScope) GetInstanceID() *string {
	parsed, err := infrautil.NewProviderID(m.GetProviderID())
	if err != nil {
		m.Error(err, "failed to parse providerID", "providerID", m.GetProviderID())
		return nil
	}
	return pointer.StringPtr(parsed.ID())
}

// GetProviderID returns the OmniMachine providerID from the spec.
func (m *MachineScope) GetProviderID() string {
	if m.OmniMachine.Spec.ProviderID != nil {
		return *m.OmniMachine.Spec.ProviderID
	}
	return ""
}

// SetProviderID sets the OmniMachine providerID in spec.
func (m *MachineScope) SetProviderID(systemID, availabilityZone string) {
	providerID := fmt.Sprintf("omni:///%s/%s", availabilityZone, systemID)
	m.OmniMachine.Spec.ProviderID = pointer.StringPtr(providerID)
}

// SetFailureDomain sets the OmniMachine systemID in spec.
func (m *MachineScope) SetFailureDomain(availabilityZone string) {
	m.OmniMachine.Spec.FailureDomain = pointer.StringPtr(availabilityZone)
}

// SetInstanceID sets the OmniMachine systemID in spec.
func (m *MachineScope) SetSystemID(systemID string) {
	m.OmniMachine.Spec.SystemID = pointer.StringPtr(systemID)
}

func (m *MachineScope) GetSystemID() string {
	return *m.OmniMachine.Spec.SystemID
}

// GetMachineState returns the OmniMachine instance state from the status.
func (m *MachineScope) GetMachineState() *infrav1beta1.MachineState {
	return m.OmniMachine.Status.MachineState
}

// SetMachineState sets the OmniMachine status instance state.
func (m *MachineScope) SetMachineState(v infrav1beta1.MachineState) {
	m.OmniMachine.Status.MachineState = &v
}
func (m *MachineScope) SetPowered(powered bool) {
	m.OmniMachine.Status.MachinePowered = powered
}

// GetMachineHostname retrns the hostname
func (m *MachineScope) GetMachineHostname() string {
	if m.OmniMachine.Status.Hostname != nil {
		return *m.OmniMachine.Status.Hostname
	}
	return ""
}

// SetMachineHostname sets the hostname
func (m *MachineScope) SetMachineHostname(hostname string) {
	m.OmniMachine.Status.Hostname = &hostname
}

func (m *MachineScope) MachineIsRunning() bool {
	state := m.GetMachineState()
	return state != nil && infrav1beta1.MachineRunningStates.Has(string(*state))
}

func (m *MachineScope) MachineIsOperational() bool {
	state := m.GetMachineState()
	return state != nil && infrav1beta1.MachineOperationalStates.Has(string(*state))
}

func (m *MachineScope) MachineIsInKnownState() bool {
	state := m.GetMachineState()
	return state != nil && infrav1beta1.MachineKnownStates.Has(string(*state))
}

// GetRawBootstrapData returns the bootstrap data from the secret in the Machine's bootstrap.dataSecretName.
func (m *MachineScope) GetRawBootstrapData() ([]byte, error) {
	if m.Machine.Spec.Bootstrap.DataSecretName == nil {
		return nil, errors.New("error retrieving bootstrap data: linked Machine's bootstrap.dataSecretName is nil")
	}

	namespace := m.Machine.Namespace

	secret := &corev1.Secret{}
	key := types.NamespacedName{Namespace: namespace, Name: *m.Machine.Spec.Bootstrap.DataSecretName}
	if err := m.client.Get(context.TODO(), key, secret); err != nil {
		return nil, errors.Wrapf(err, "failed to retrieve bootstrap data secret for OmniMachine %s/%s", namespace, m.Machine.Name)
	}

	value, ok := secret.Data["value"]
	if !ok {
		return nil, errors.New("error retrieving bootstrap data: secret value key is missing")
	}

	return value, nil
}

// SetNodeProviderID patches the node with the ID
func (m *MachineScope) SetNodeProviderID() error {
	ctx := context.TODO()
	remoteClient, err := m.tracker.GetClient(ctx, util.ObjectKey(m.Cluster))
	if err != nil {
		return err
	}

	node := &corev1.Node{}
	if err := remoteClient.Get(ctx, client.ObjectKey{Name: m.GetMachineHostname()}, node); err != nil {
		return err
	}

	providerID := m.GetProviderID()
	if node.Spec.ProviderID == providerID {
		return nil
	}

	patchHelper, err := patch.NewHelper(node, remoteClient)
	if err != nil {
		return err
	}

	node.Spec.ProviderID = providerID

	return patchHelper.Patch(ctx, node)
}
