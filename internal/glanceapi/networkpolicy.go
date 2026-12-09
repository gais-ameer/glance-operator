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
	glancev1 "github.com/openstack-k8s-operators/glance-operator/api/v1beta1"
	"github.com/openstack-k8s-operators/glance-operator/internal/glance"
	"github.com/openstack-k8s-operators/lib-common/modules/common"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

// NetworkPolicy returns the NetworkPolicy protecting a GlanceAPI's pods.
// The prototype scope is the OpenStackClient -> Glance API ingress path:
// direct clients in the same namespace must carry the RHOSO OpenStackClient
// label service=openstackclient. Glance API peers may reach each other on
// TCP/9292, and the OpenShift router is allowed for API types that expose a
// public endpoint. Egress is not isolated by this policy.
func NetworkPolicy(
	instance *glancev1.GlanceAPI,
	labels map[string]string,
) *networkingv1.NetworkPolicy {
	ingress := []networkingv1.NetworkPolicyIngressRule{
		// Allow same-namespace OpenStackClient pods to call the API.
		{
			From: []networkingv1.NetworkPolicyPeer{
				{
					PodSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"service": "openstackclient",
						},
					},
				},
			},
			Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlanceInternalPort)},
		},
		// Allow same-namespace Glance API peers for distributed image import.
		{
			From: []networkingv1.NetworkPolicyPeer{
				{
					PodSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							common.AppSelector:       glance.ServiceName,
							common.ComponentSelector: glance.Component,
						},
					},
				},
			},
			Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlanceInternalPort)},
		},
	}
	if instance.Spec.APIType == glancev1.APISingle || instance.Spec.APIType == glancev1.APIExternal {
		// Allow OpenShift routers to forward public Route requests to the API.
		ingress = append(ingress, networkingv1.NetworkPolicyIngressRule{
			From: []networkingv1.NetworkPolicyPeer{
				{
					NamespaceSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"policy-group.network.openshift.io/ingress": "",
						},
					},
				},
			},
			Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlancePublicPort)},
		})
	}

	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      instance.Name + "-network-policy",
			Namespace: instance.Namespace,
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{
				MatchLabels: labels,
			},
			PolicyTypes: []networkingv1.PolicyType{
				networkingv1.PolicyTypeIngress,
			},
			Ingress: ingress,
		},
	}
}

func tcpPort(port int32) networkingv1.NetworkPolicyPort {
	return networkingv1.NetworkPolicyPort{
		Protocol: ptr.To(corev1.ProtocolTCP),
		Port:     ptr.To(intstr.FromInt32(port)),
	}
}
