/*
Copyright 2026 Red Hat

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

package glanceapi

import (
	"time"

	glancev1 "github.com/openstack-k8s-operators/glance-operator/api/v1beta1"
	"github.com/openstack-k8s-operators/glance-operator/internal/glance"
	"github.com/openstack-k8s-operators/lib-common/modules/common/networkpolicy"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GlanceToServicesNetworkPolicy builds the NetworkPolicy for a GlanceAPI's
// pods covering traffic to/from other OpenStack services (PodSelector:
// serviceLabels). It allows ingress on port 9292 from nova-api, nova-conductor,
// cinder-api, cinder-volume, ironic-conductor, octavia-worker, and horizon;
// and egress to barbican-api (9311).
func GlanceToServicesNetworkPolicy(instance *glancev1.GlanceAPI, serviceLabels map[string]string) *networkpolicy.NetworkPolicy {
	return &networkpolicy.NetworkPolicy{
		Name:      instance.Name + "-network-policy",
		Namespace: instance.Namespace,
		PodSelector: metav1.LabelSelector{
			MatchLabels: serviceLabels,
		},
		PolicyTypes: []networkingv1.PolicyType{
			networkingv1.PolicyTypeIngress,
			networkingv1.PolicyTypeEgress,
		},
		Ingress: []networkingv1.NetworkPolicyIngressRule{
			{
				From: []networkingv1.NetworkPolicyPeer{
					// Ingress rule from nova-api pods (selectors: service=nova-api) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"service": "nova-api"}}},
					// Ingress rule from nova-conductor pods (selectors: service=nova-conductor) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"service": "nova-conductor"}}},
					// Ingress rule from cinder-api pods (selectors: component=cinder-api, service=cinder) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"component": "cinder-api", "service": "cinder"}}},
					// Ingress rule from cinder-volume pods (selectors: component=cinder-volume, service=cinder) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"component": "cinder-volume", "service": "cinder"}}},
					// Ingress rule from ironic-conductor pods (selectors: service=ironic, component=conductor) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"service": "ironic", "component": "conductor"}}},
					// Ingress rule from octavia-worker pods (selectors: service=octavia-worker) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"service": "octavia-worker"}}},
					// Ingress rule from horizon pods (selectors: owner=horizon, service=horizon) to ports 9292/TCP
					{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"owner": "horizon", "service": "horizon"}}},
				},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(glance.GlanceInternalPort)}},
			},
		},
		Egress: []networkingv1.NetworkPolicyEgressRule{
			{
				// Egress rule to barbican-api pods (selectors: component=barbican-api, service=barbican) to ports 9311/TCP
				To:    []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"component": "barbican-api", "service": "barbican"}}}},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(9311)}},
			},
		},
		Timeout: 5 * time.Second,
	}
}
