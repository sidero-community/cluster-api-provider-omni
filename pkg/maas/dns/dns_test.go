package dns

import (
	"context"
	"net"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/gomega"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2/klogr"
	"sigs.k8s.io/cluster-api/api/v1beta1"

	infrav1beta1 "github.com/sidero-community/cluster-api-provider-omni/api/v1beta1"
	mockclientset "github.com/sidero-community/cluster-api-provider-omni/pkg/omni/client/mock"
	"github.com/sidero-community/cluster-api-provider-omni/pkg/omni/scope"
)

func TestDNS(t *testing.T) {
	log := klogr.New()
	cluster := &v1beta1.Cluster{
		ObjectMeta: v1.ObjectMeta{
			Name: "a",
		},
	}
	omniCluster := &infrav1beta1.MaasCluster{
		Spec: infrav1beta1.MaasClusterSpec{
			DNSDomain: "b.com",
		},
	}

	t.Run("reconcile dns", func(t *testing.T) {
		g := NewGomegaWithT(t)
		ctrl := gomock.NewController(t)
		mockClientSetInterface := mockclientset.NewMockClientSetInterface(ctrl)
		mockDNSResources := mockclientset.NewMockDNSResources(ctrl)
		mockDNSResourceBuilder := mockclientset.NewMockDNSResourceBuilder(ctrl)
		s := &Service{
			scope: &scope.ClusterScope{
				Logger:      log,
				Cluster:     cluster,
				MaasCluster: omniCluster,
			},
			omniClient: mockClientSetInterface,
		}
		mockClientSetInterface.EXPECT().DNSResources().Return(mockDNSResources)
		mockDNSResources.EXPECT().List(context.Background(), gomock.Any()).Return(nil, nil)
		mockClientSetInterface.EXPECT().DNSResources().Return(mockDNSResources)
		mockDNSResources.EXPECT().Builder().Return(mockDNSResourceBuilder)
		mockDNSResourceBuilder.EXPECT().WithFQDN(gomock.Any()).Return(mockDNSResourceBuilder)
		mockDNSResourceBuilder.EXPECT().WithAddressTTL("10").Return(mockDNSResourceBuilder)
		mockDNSResourceBuilder.EXPECT().WithIPAddresses(nil).Return(mockDNSResourceBuilder)
		mockDNSResourceBuilder.EXPECT().Create(context.Background())
		err := s.ReconcileDNS()

		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(s.scope.GetDNSName()).To(ContainSubstring(cluster.Name))
		g.Expect(s.scope.GetDNSName()).To(ContainSubstring(omniCluster.Spec.DNSDomain))
	})

	t.Run("update dns attachment", func(t *testing.T) {
		g := NewGomegaWithT(t)
		ctrl := gomock.NewController(t)
		mockClientSetInterface := mockclientset.NewMockClientSetInterface(ctrl)
		mockDNSResources := mockclientset.NewMockDNSResources(ctrl)
		mockDNSResource := mockclientset.NewMockDNSResource(ctrl)
		mockDNSResourceModifier := mockclientset.NewMockDNSResourceModifier(ctrl)
		s := &Service{
			scope: &scope.ClusterScope{
				Logger:      log,
				Cluster:     cluster,
				MaasCluster: omniCluster,
			},
			omniClient: mockClientSetInterface,
		}

		mockClientSetInterface.EXPECT().DNSResources().Return(mockDNSResources)
		mockDNSResources.EXPECT().List(context.Background(), gomock.Any()).Return([]omniclient.DNSResource{mockDNSResource}, nil)
		mockDNSResource.EXPECT().Modifier().Return(mockDNSResourceModifier)
		mockDNSResourceModifier.EXPECT().SetIPAddresses([]string{"1.1.1.1", "8.8.8.8"}).Return(mockDNSResourceModifier)
		mockDNSResourceModifier.EXPECT().Modify(context.Background()).Return(mockDNSResource, nil)

		err := s.UpdateDNSAttachments([]string{"1.1.1.1", "8.8.8.8"})

		g.Expect(err).ToNot(HaveOccurred())
	})

	t.Run("machine is registered", func(t *testing.T) {
		g := NewGomegaWithT(t)
		ctrl := gomock.NewController(t)
		mockClientSetInterface := mockclientset.NewMockClientSetInterface(ctrl)
		mockDNSResources := mockclientset.NewMockDNSResources(ctrl)
		mockDNSResource := mockclientset.NewMockDNSResource(ctrl)
		mockIPAddress := mockclientset.NewMockIPAddress(ctrl)
		s := &Service{
			scope: &scope.ClusterScope{
				Logger:      log,
				Cluster:     cluster,
				MaasCluster: omniCluster,
			},
			omniClient: mockClientSetInterface,
		}
		mockClientSetInterface.EXPECT().DNSResources().Return(mockDNSResources)
		mockDNSResources.EXPECT().List(context.Background(), gomock.Any()).Return([]omniclient.DNSResource{mockDNSResource}, nil)
		mockDNSResource.EXPECT().IPAddresses().Return([]omniclient.IPAddress{mockIPAddress})
		mockIPAddress.EXPECT().IP().Return(net.ParseIP("1.1.1.1"))
		mockIPAddress.EXPECT().IP().Return(net.ParseIP("8.8.8.8"))

		res, err := s.MachineIsRegisteredWithAPIServerDNS(&infrav1beta1.Machine{
			Addresses: []v1beta1.MachineAddress{
				{
					Type:    v1beta1.MachineInternalIP,
					Address: "1.1.1.1",
				},
				{
					Type:    v1beta1.MachineInternalIP,
					Address: "8.8.8.8",
				},
			},
		})

		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(res).To(BeTrue())
	})
}
