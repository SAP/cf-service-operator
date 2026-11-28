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
var servicebindinglog = logf.Log.WithName("servicebinding-resource")

func (r *ServiceBinding) Default() {
	servicebindinglog.V(2).Info("Default", "name", r.Name)

	if r.Labels == nil {
		r.Labels = make(map[string]string)
	}
	r.Labels[LabelKeyServiceInstance] = r.Spec.ServiceInstanceName

	if r.Spec.Name == "" {
		r.Spec.Name = r.Name
	}
	if r.Spec.SecretName == "" {
		r.Spec.SecretName = r.Name
	}
}

func (r *ServiceBinding) ValidateCreate() (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate create", "name", r.Name)

	return nil, nil
}

func (r *ServiceBinding) ValidateUpdate(old runtime.Object) (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate update", "name", r.Name)
	s := old.(*ServiceBinding)
	// Call the defaulting webhook logic for the old object (because defaulting through the webhook might be incomplete in case of generateName usage)
	s.Name = r.Name
	s.Default()

	// TODO: why not to allow name updates ?
	if r.Spec.Name != s.Spec.Name {
		return nil, fmt.Errorf("spec.name is immutable")
	}

	if r.Spec.ServiceInstanceName != s.Spec.ServiceInstanceName {
		return nil, fmt.Errorf("spec.serviceInstanceName is immutable")
	}

	return nil, nil
}

func (r *ServiceBinding) ValidateDelete() (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate delete", "name", r.Name)

	return nil, nil
}

type ServiceBindingWebhook struct{}

func (w *ServiceBindingWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &ServiceBinding{}).
		WithValidator(w).
		WithDefaulter(w).
		Complete()
}

func (w *ServiceBindingWebhook) Default(ctx context.Context, obj *ServiceBinding) error {
	servicebindinglog.V(2).Info("Default", "name", obj.Name)

	obj.Default()

	return nil
}

func (w *ServiceBindingWebhook) ValidateCreate(ctx context.Context, obj *ServiceBinding) (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate create", "name", obj.Name)

	return obj.ValidateCreate()
}

func (w *ServiceBindingWebhook) ValidateUpdate(ctx context.Context, oldObj *ServiceBinding, newObj *ServiceBinding) (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate update", "name", newObj.Name)

	return newObj.ValidateUpdate(oldObj)
}

func (w *ServiceBindingWebhook) ValidateDelete(ctx context.Context, obj *ServiceBinding) (admission.Warnings, error) {
	servicebindinglog.V(2).Info("Validate delete", "name", obj.Name)

	return obj.ValidateDelete()
}
