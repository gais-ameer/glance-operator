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

package glance

import (
	"time"

	glancev1 "github.com/openstack-k8s-operators/glance-operator/api/v1beta1"
	"github.com/openstack-k8s-operators/lib-common/modules/common"
	"github.com/openstack-k8s-operators/lib-common/modules/common/networkpolicy"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OpenstackOperatorNetworkPolicy builds an egress-only NetworkPolicy for
// every glance pod (PodSelector: service=glance - covers glance-api,
// glance-db-sync, glance-db-purge, and glance-image-cache alike), allowing
// egress to keystone (5000), mariadb (3306), memcached (11211), cluster DNS
// (53/UDP+TCP), and rabbitmq (5671/5672).
//
// This is a reference template, not something glance-operator's controller
// reconciles: every one of these rules is generic, cross-cutting
// infrastructure that every OpenStack service needs, not something specific
// to Glance. The real implementation belongs in openstack-operator as a
// single shared NetworkPolicy covering all services, not duplicated per
// service operator. Until that exists, apply the equivalent
// of what this function builds manually rather than
// relying on glance-operator to create it - that's why
// it isn't wired into glance_controller.go.
func OpenstackOperatorNetworkPolicy(instance *glancev1.Glance) *networkpolicy.NetworkPolicy {
	return &networkpolicy.NetworkPolicy{
		Name:      "openstack-operator-network-policy",
		Namespace: instance.Namespace,
		PodSelector: metav1.LabelSelector{
			MatchLabels: map[string]string{common.AppSelector: ServiceName},
		},
		PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeEgress},
		Egress: []networkingv1.NetworkPolicyEgressRule{
			{
				// Egress rule to keystone pods (selectors: service=keystone) to ports 5000/TCP
				To:    []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"service": "keystone"}}}},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(5000)}},
			},
			{
				// Egress rule to mariadb pods (selectors: app=galera) to ports 3306/TCP
				To:    []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "galera"}}}},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(3306)}},
			},
			{
				// Egress rule to memcached pods (selectors: app=memcached, service=memcached) to ports 11211/TCP
				To:    []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "memcached", "service": "memcached"}}}},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(11211)}},
			},
			{
				// Egress rule to openshift-dns namespace (namespaceSelector: kubernetes.io/metadata.name=openshift-dns) to ports 53/UDP, 53/TCP
				To: []networkingv1.NetworkPolicyPeer{{
					NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"kubernetes.io/metadata.name": "openshift-dns"}},
				}},
				Ports: []networkingv1.NetworkPolicyPort{
					{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolUDP), Port: networkpolicy.PortPtr(53)},
					{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(53)},
				},
			},
			{
				// Egress rule to rabbitmq pods (selectors: app.kubernetes.io/name=rabbitmq, app.kubernetes.io/component=rabbitmq) to ports 5671/TCP, 5672/TCP
				To: []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"app.kubernetes.io/name": "rabbitmq", "app.kubernetes.io/component": "rabbitmq"}}}},
				Ports: []networkingv1.NetworkPolicyPort{
					{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(5671)},
					{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(5672)},
				},
			},
		},
		Timeout: 5 * time.Second,
	}
}

// GlancePeersNetworkPolicy builds a NetworkPolicy allowing every glance
// pod (PodSelector: service=glance - glance-api, glance-db-sync,
// glance-db-purge, glance-image-cache) to reach every other glance pod on
// port 9292, in both directions.
func GlancePeersNetworkPolicy(instance *glancev1.Glance) *networkpolicy.NetworkPolicy {
	allGlancePods := networkingv1.NetworkPolicyPeer{
		PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{common.AppSelector: ServiceName}},
	}

	return &networkpolicy.NetworkPolicy{
		Name:      "glance-peers-network-policy",
		Namespace: instance.Namespace,
		PodSelector: metav1.LabelSelector{
			MatchLabels: map[string]string{common.AppSelector: ServiceName},
		},
		PolicyTypes: []networkingv1.PolicyType{
			networkingv1.PolicyTypeIngress,
			networkingv1.PolicyTypeEgress,
		},
		Ingress: []networkingv1.NetworkPolicyIngressRule{
			{
				// Ingress rule from glance pods (selectors: service=glance) to ports 9292/TCP
				From:  []networkingv1.NetworkPolicyPeer{allGlancePods},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(GlanceInternalPort)}},
			},
		},
		Egress: []networkingv1.NetworkPolicyEgressRule{
			{
				// Egress rule to glance pods (selectors: service=glance) to ports 9292/TCP
				To:    []networkingv1.NetworkPolicyPeer{allGlancePods},
				Ports: []networkingv1.NetworkPolicyPort{{Protocol: networkpolicy.ProtocolPtr(corev1.ProtocolTCP), Port: networkpolicy.PortPtr(GlanceInternalPort)}},
			},
		},
		Timeout: 5 * time.Second,
	}
}
