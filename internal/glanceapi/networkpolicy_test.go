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
	"testing"

	. "github.com/onsi/gomega" //revive:disable:dot-imports
	glancev1 "github.com/openstack-k8s-operators/glance-operator/api/v1beta1"
	"github.com/openstack-k8s-operators/glance-operator/internal/glance"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestNetworkPolicy(t *testing.T) {
	podLabels := map[string]string{
		"service":   "glance",
		"component": "glance-api",
		"owner":     "glance",
	}
	clientPeer := networkingv1.NetworkPolicyPeer{
		PodSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{
				"service": "openstackclient",
			},
		},
	}
	apiPeer := networkingv1.NetworkPolicyPeer{
		PodSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{
				"service":   "glance",
				"component": "glance-api",
			},
		},
	}
	routerPeer := networkingv1.NetworkPolicyPeer{
		NamespaceSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{
				"policy-group.network.openshift.io/ingress": "",
			},
		},
	}

	for _, tc := range []struct {
		name    string
		apiType string
		router  bool
	}{
		{name: "internal", apiType: glancev1.APIInternal},
		{name: "single", apiType: glancev1.APISingle, router: true},
		{name: "external", apiType: glancev1.APIExternal, router: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			instance := &glancev1.GlanceAPI{
				ObjectMeta: metav1.ObjectMeta{Name: "glance", Namespace: "openstack"},
			}
			instance.Spec.APIType = tc.apiType

			np := NetworkPolicy(instance, podLabels)

			g.Expect(np.Name).To(Equal("glance-network-policy"))
			g.Expect(np.Namespace).To(Equal("openstack"))
			g.Expect(np.Spec.PodSelector.MatchLabels).To(Equal(podLabels))
			g.Expect(np.Spec.PolicyTypes).To(ConsistOf(networkingv1.PolicyTypeIngress))
			g.Expect(np.Spec.Egress).To(BeEmpty())

			// PodSelector-only peers are same-namespace and must match exactly;
			// no client lacking service=openstackclient is allowed.
			ingress := []networkingv1.NetworkPolicyIngressRule{
				{
					From:  []networkingv1.NetworkPolicyPeer{clientPeer},
					Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlanceInternalPort)},
				},
				{
					From:  []networkingv1.NetworkPolicyPeer{apiPeer},
					Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlanceInternalPort)},
				},
			}
			if tc.router {
				ingress = append(ingress, networkingv1.NetworkPolicyIngressRule{
					From:  []networkingv1.NetworkPolicyPeer{routerPeer},
					Ports: []networkingv1.NetworkPolicyPort{tcpPort(glance.GlancePublicPort)},
				})
			}
			g.Expect(np.Spec.Ingress).To(ConsistOf(ingress))
		})
	}
}
