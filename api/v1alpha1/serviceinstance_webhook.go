/*
SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and cf-service-operator contributors
SPDX-License-Identifier: Apache-2.0
*/

package v1alpha1

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var serviceinstancelog = logf.Log.WithName("serviceinstance-resource")

func (r *ServiceInstance) Default() {
	serviceinstancelog.V(2).Info("Default", "name", r.Name)

	if r.Labels == nil {
		r.Labels = make(map[string]string)
	}
	if r.Spec.ClusterSpaceName != "" {
		r.Labels[LabelKeyClusterSpace] = r.Spec.ClusterSpaceName
	}
	if r.Spec.SpaceName != "" {
		r.Labels[LabelKeySpace] = r.Spec.SpaceName
	}

	if r.Spec.Name == "" {
		r.Spec.Name = r.Name
	}
}

func (r *ServiceInstance) ValidateCreate() (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate create", "name", r.Name)

	if !(r.Spec.SpaceName != "" && r.Spec.ClusterSpaceName == "" ||
		r.Spec.SpaceName == "" && r.Spec.ClusterSpaceName != "") {
		return nil, fmt.Errorf("exactly one of spec.spaceName or spec.clusterSpaceName must be specified")
	}

	if !(r.Spec.ServiceOfferingName != "" && r.Spec.ServicePlanName != "" && r.Spec.ServicePlanGuid == "" ||
		r.Spec.ServiceOfferingName == "" && r.Spec.ServicePlanName == "" && r.Spec.ServicePlanGuid != "") {
		return nil, fmt.Errorf("exactly one of spec.serviceOfferingName plus spec.servicePlanName or spec.servicePlanGuid must be specified")
	}

	return nil, nil
}

func (r *ServiceInstance) ValidateUpdate(old runtime.Object) (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate update", "name", r.Name)
	s := old.(*ServiceInstance)
	// Call the defaulting webhook logic for the old object (because defaulting through the webhook might be incomplete in case of generateName usage)
	s.Name = r.Name
	s.Default()

	// TODO: why not to allow name updates ?
	if r.Spec.Name != s.Spec.Name {
		return nil, fmt.Errorf("spec.name is immutable")
	}

	if r.Spec.ClusterSpaceName != s.Spec.ClusterSpaceName {
		return nil, fmt.Errorf("spec.clusterSpaceName is immutable")
	}

	if r.Spec.SpaceName != s.Spec.SpaceName {
		return nil, fmt.Errorf("spec.spaceName is immutable")
	}

	if r.Spec.ServiceOfferingName != s.Spec.ServiceOfferingName {
		return nil, fmt.Errorf("spec.serviceOfferingName is immutable")
	}

	if r.Spec.ServicePlanName != s.Spec.ServicePlanName {
		return nil, fmt.Errorf("spec.servicePlanName is immutable")
	}

	if r.Spec.ServicePlanGuid != s.Spec.ServicePlanGuid {
		return nil, fmt.Errorf("spec.servicePlanGuid is immutable")
	}

	return nil, nil
}

func (r *ServiceInstance) ValidateDelete() (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate delete", "name", r.Name)

	return nil, nil
}

type ServiceInstanceWebhook struct{}

func (w *ServiceInstanceWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &ServiceInstance{}).
		WithValidator(w).
		WithDefaulter(w).
		Complete()
}

func (w *ServiceInstanceWebhook) Default(ctx context.Context, obj *ServiceInstance) error {
	serviceinstancelog.V(2).Info("Default", "name", obj.Name)

	obj.Default()

	return nil
}

func (w *ServiceInstanceWebhook) ValidateCreate(ctx context.Context, obj *ServiceInstance) (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate create", "name", obj.Name)

	return obj.ValidateCreate()
}

func (w *ServiceInstanceWebhook) ValidateUpdate(ctx context.Context, oldObj *ServiceInstance, newObj *ServiceInstance) (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate update", "name", newObj.Name)

	return newObj.ValidateUpdate(oldObj)
}

func (w *ServiceInstanceWebhook) ValidateDelete(ctx context.Context, obj *ServiceInstance) (admission.Warnings, error) {
	serviceinstancelog.V(2).Info("Validate delete", "name", obj.Name)

	return obj.ValidateDelete()
}
