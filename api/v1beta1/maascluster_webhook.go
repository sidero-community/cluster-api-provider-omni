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
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// log is for logging in this package.
var omniclusterlog = logf.Log.WithName("omnicluster-resource")

func (r *OmniCluster) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-infrastructure-cluster-x-k8s-io-v1beta1-omnicluster,mutating=true,failurePolicy=fail,groups=infrastructure.cluster.x-k8s.io,resources=omniclusters,verbs=create;update,versions=v1beta1,name=momnicluster.kb.io,sideEffects=None,admissionReviewVersions=v1beta1;v1
//+kubebuilder:webhook:verbs=create;update,path=/validate-infrastructure-cluster-x-k8s-io-v1beta1-omnicluster,mutating=false,failurePolicy=fail,groups=infrastructure.cluster.x-k8s.io,resources=omniclusters,versions=v1beta1,name=vomnicluster.kb.io,sideEffects=None,admissionReviewVersions=v1beta1;v1

var (
	_ webhook.Defaulter = &OmniCluster{}
	_ webhook.Validator = &OmniCluster{}
)

// Default implements webhook.Defaulter so a webhook will be registered for the type
func (r *OmniCluster) Default() {
	omniclusterlog.Info("default", "name", r.Name)
}

// ValidateCreate implements webhook.Validator so a webhook will be registered for the type
func (r *OmniCluster) ValidateCreate() (admission.Warnings, error) {
	omniclusterlog.Info("validate create", "name", r.Name)
	return nil, nil
}

// ValidateUpdate implements webhook.Validator so a webhook will be registered for the type
func (r *OmniCluster) ValidateUpdate(old runtime.Object) (admission.Warnings, error) {
	omniclusterlog.Info("validate update", "name", r.Name)
	oldC, ok := old.(*OmniCluster)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("expected a OmniCluster but got a %T", old))
	}

	if r.Spec.DNSDomain != oldC.Spec.DNSDomain {
		return nil, apierrors.NewBadRequest("changing cluster DNS Domain not allowed")
	}
	return nil, nil
}

// ValidateDelete implements webhook.Validator so a webhook will be registered for the type
func (r *OmniCluster) ValidateDelete() (admission.Warnings, error) {
	omniclusterlog.Info("validate delete", "name", r.Name)
	return nil, nil
}
