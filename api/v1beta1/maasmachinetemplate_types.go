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

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OmniMachineTemplateSpec defines the desired state of OmniMachineTemplate
type OmniMachineTemplateSpec struct {
	Template OmniMachineTemplateResource `json:"template"`
}

// OmniMachineTemplateResource describes the data needed to create a OmniMachine from a template
type OmniMachineTemplateResource struct {
	// Spec is the specification of the desired behavior of the machine.
	Spec OmniMachineSpec `json:"spec"`
}

// +kubebuilder:resource:path=omnimachinetemplates,scope=Namespaced,categories=cluster-api
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:storageversion

// OmniMachineTemplate is the Schema for the omnimachinetemplates API
type OmniMachineTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec OmniMachineTemplateSpec `json:"spec,omitempty"`
}

//+kubebuilder:object:root=true

// OmniMachineTemplateList contains a list of OmniMachineTemplate
type OmniMachineTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OmniMachineTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OmniMachineTemplate{}, &OmniMachineTemplateList{})
}
