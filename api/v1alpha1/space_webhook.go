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
var spacelog = logf.Log.WithName("space-resource")

func (r *Space) Default() {
	spacelog.V(2).Info("Default", "name", r.Name)

	if r.Spec.Guid == "" && r.Spec.Name == "" {
		r.Spec.Name = r.Name
	}
}

func (r *Space) ValidateCreate() (admission.Warnings, error) {
	spacelog.V(2).Info("Validate create", "name", r.Name)
	// Call the defaulting logic again (because defaulting might be incomplete in case of generateName usage)
	if r.Name == "" && r.GenerateName != "" {
		r.Name = r.GenerateName + "xxxxx"
	}
	r.Default()

	if !(r.Spec.Guid != "" && r.Spec.Name == "" && r.Spec.OrganizationName == "" ||
		r.Spec.Guid == "" && r.Spec.Name != "" && r.Spec.OrganizationName != "") {
		return nil, fmt.Errorf("exactly one of spec.guid or spec.name plus spec.organizationName must be specified")
	}

	return nil, nil
}

func (r *Space) ValidateUpdate(old runtime.Object) (admission.Warnings, error) {
	spacelog.V(2).Info("Validate update", "name", r.Name)
	s := old.(*Space)
	// Call the defaulting webhook logic for the old object (because defaulting through the webhook might be incomplete in case of generateName usage)
	s.Name = r.Name
	s.Default()

	if r.Spec.Guid != s.Spec.Guid {
		return nil, fmt.Errorf("spec.guid is immutable")
	}

	// TODO: why not to allow name updates ?
	if r.Spec.Name != s.Spec.Name {
		return nil, fmt.Errorf("spec.name is immutable")
	}

	if r.Spec.OrganizationName != s.Spec.OrganizationName {
		return nil, fmt.Errorf("spec.organizationName is immutable")
	}

	return nil, nil
}

func (r *Space) ValidateDelete() (admission.Warnings, error) {
	spacelog.V(2).Info("Validate delete", "name", r.Name)

	return nil, nil
}

type SpaceWebhook struct{}

func (w *SpaceWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &Space{}).
		WithValidator(w).
		WithDefaulter(w).
		Complete()
}

func (w *SpaceWebhook) Default(ctx context.Context, obj *Space) error {
	spacelog.V(2).Info("Default", "name", obj.Name)

	obj.Default()

	return nil
}

func (w *SpaceWebhook) ValidateCreate(ctx context.Context, obj *Space) (admission.Warnings, error) {
	spacelog.V(2).Info("Validate create", "name", obj.Name)

	return obj.ValidateCreate()
}

func (w *SpaceWebhook) ValidateUpdate(ctx context.Context, oldObj *Space, newObj *Space) (admission.Warnings, error) {
	spacelog.V(2).Info("Validate update", "name", newObj.Name)

	return newObj.ValidateUpdate(oldObj)
}

func (w *SpaceWebhook) ValidateDelete(ctx context.Context, obj *Space) (admission.Warnings, error) {
	clusterspacelog.V(2).Info("Validate delete", "name", obj.Name)

	return obj.ValidateDelete()
}
