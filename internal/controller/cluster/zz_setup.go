// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	providerconfig "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/providerconfig"
	cloudbackupplan "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/cloudbackupplan"
	computeimage "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/computeimage"
	computeimageaccess "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/computeimageaccess"
	computeimageaccessaccept "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/computeimageaccessaccept"
	computevolume "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/computevolume"
	containerregistry "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/containerregistry"
	containerregistrytoken "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/containerregistrytoken"
	dbaasclickhousedatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasclickhousedatastore"
	dbaasclickhouseshardgroup "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasclickhouseshardgroup"
	dbaasfirewall "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasfirewall"
	dbaasgrant "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasgrant"
	dbaaskafkaacl "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaskafkaacl"
	dbaaskafkadatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaskafkadatastore"
	dbaaskafkatopic "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaskafkatopic"
	dbaasmysqldatabase "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasmysqldatabase"
	dbaasmysqldatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasmysqldatastore"
	dbaasopensearchdatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasopensearchdatastore"
	dbaaspostgresqldatabase "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaspostgresqldatabase"
	dbaaspostgresqldatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaspostgresqldatastore"
	dbaaspostgresqlextension "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaspostgresqlextension"
	dbaaspostgresqllogicalreplicationslot "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaaspostgresqllogicalreplicationslot"
	dbaasprometheusmetrictoken "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasprometheusmetrictoken"
	dbaasredisdatastore "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasredisdatastore"
	dbaasuser "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dbaasuser"
	dedicatedprivatesubnet "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dedicatedprivatesubnet"
	dedicatedserver "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dedicatedserver"
	dedicatedsshkey "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dedicatedsshkey"
	dnsrrset "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dnsrrset"
	dnszone "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/dnszone"
	filestorageshare "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/filestorageshare"
	filestorageshareaccess "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/filestorageshareaccess"
	globalrouter "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalrouter"
	globalrouterdedicatednetwork "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalrouterdedicatednetwork"
	globalrouterdedicatedsubnet "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalrouterdedicatedsubnet"
	globalrouterstaticroute "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalrouterstaticroute"
	globalroutervpcnetwork "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalroutervpcnetwork"
	globalroutervpcsubnet "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/globalroutervpcsubnet"
	iamgroup "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamgroup"
	iamgroupmembership "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamgroupmembership"
	iamoidcfederation "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamoidcfederation"
	iamoidcfederationgroupmappings "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamoidcfederationgroupmappings"
	iams3credentials "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iams3credentials"
	iamsamlfederation "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamsamlfederation"
	iamsamlfederationcertificate "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamsamlfederationcertificate"
	iamsamlfederationgroupmappings "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamsamlfederationgroupmappings"
	iamserviceuser "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamserviceuser"
	iamuser "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/iamuser"
	mkscluster "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/mkscluster"
	mksnodegroup "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/mksnodegroup"
	privatednsservice "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/privatednsservice"
	privatednszone "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/privatednszone"
	secretsmanagercertificate "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/secretsmanagercertificate"
	secretsmanagersecret "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/secretsmanagersecret"
	vpcfloatingip "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcfloatingip"
	vpcfloatingipassociation "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcfloatingipassociation"
	vpckeypair "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpckeypair"
	vpclicense "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpclicense"
	vpcnetwork "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcnetwork"
	vpcnetworksubnet "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcnetworksubnet"
	vpcnetworksubnetroute "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcnetworksubnetroute"
	vpcport "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcport"
	vpcportforwarding "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcportforwarding"
	vpcportsecuritygroupassociation "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcportsecuritygroupassociation"
	vpcproject "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcproject"
	vpcpublicport "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcpublicport"
	vpcpublicsubnet "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcpublicsubnet"
	vpcrbacpolicy "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcrbacpolicy"
	vpcrouter "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcrouter"
	vpcrouterinterface "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcrouterinterface"
	vpcrouterroute "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcrouterroute"
	vpcrouterroutes "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcrouterroutes"
	vpcsecuritygroup "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcsecuritygroup"
	vpcsecuritygrouprule "github.com/STASiAN/crossplane-provider-selectel/internal/controller/cluster/selectel/vpcsecuritygrouprule"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		providerconfig.Setup,
		cloudbackupplan.Setup,
		computeimage.Setup,
		computeimageaccess.Setup,
		computeimageaccessaccept.Setup,
		computevolume.Setup,
		containerregistry.Setup,
		containerregistrytoken.Setup,
		dbaasclickhousedatastore.Setup,
		dbaasclickhouseshardgroup.Setup,
		dbaasfirewall.Setup,
		dbaasgrant.Setup,
		dbaaskafkaacl.Setup,
		dbaaskafkadatastore.Setup,
		dbaaskafkatopic.Setup,
		dbaasmysqldatabase.Setup,
		dbaasmysqldatastore.Setup,
		dbaasopensearchdatastore.Setup,
		dbaaspostgresqldatabase.Setup,
		dbaaspostgresqldatastore.Setup,
		dbaaspostgresqlextension.Setup,
		dbaaspostgresqllogicalreplicationslot.Setup,
		dbaasprometheusmetrictoken.Setup,
		dbaasredisdatastore.Setup,
		dbaasuser.Setup,
		dedicatedprivatesubnet.Setup,
		dedicatedserver.Setup,
		dedicatedsshkey.Setup,
		dnsrrset.Setup,
		dnszone.Setup,
		filestorageshare.Setup,
		filestorageshareaccess.Setup,
		globalrouter.Setup,
		globalrouterdedicatednetwork.Setup,
		globalrouterdedicatedsubnet.Setup,
		globalrouterstaticroute.Setup,
		globalroutervpcnetwork.Setup,
		globalroutervpcsubnet.Setup,
		iamgroup.Setup,
		iamgroupmembership.Setup,
		iamoidcfederation.Setup,
		iamoidcfederationgroupmappings.Setup,
		iams3credentials.Setup,
		iamsamlfederation.Setup,
		iamsamlfederationcertificate.Setup,
		iamsamlfederationgroupmappings.Setup,
		iamserviceuser.Setup,
		iamuser.Setup,
		mkscluster.Setup,
		mksnodegroup.Setup,
		privatednsservice.Setup,
		privatednszone.Setup,
		secretsmanagercertificate.Setup,
		secretsmanagersecret.Setup,
		vpcfloatingip.Setup,
		vpcfloatingipassociation.Setup,
		vpckeypair.Setup,
		vpclicense.Setup,
		vpcnetwork.Setup,
		vpcnetworksubnet.Setup,
		vpcnetworksubnetroute.Setup,
		vpcport.Setup,
		vpcportforwarding.Setup,
		vpcportsecuritygroupassociation.Setup,
		vpcproject.Setup,
		vpcpublicport.Setup,
		vpcpublicsubnet.Setup,
		vpcrbacpolicy.Setup,
		vpcrouter.Setup,
		vpcrouterinterface.Setup,
		vpcrouterroute.Setup,
		vpcrouterroutes.Setup,
		vpcsecuritygroup.Setup,
		vpcsecuritygrouprule.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		providerconfig.SetupGated,
		cloudbackupplan.SetupGated,
		computeimage.SetupGated,
		computeimageaccess.SetupGated,
		computeimageaccessaccept.SetupGated,
		computevolume.SetupGated,
		containerregistry.SetupGated,
		containerregistrytoken.SetupGated,
		dbaasclickhousedatastore.SetupGated,
		dbaasclickhouseshardgroup.SetupGated,
		dbaasfirewall.SetupGated,
		dbaasgrant.SetupGated,
		dbaaskafkaacl.SetupGated,
		dbaaskafkadatastore.SetupGated,
		dbaaskafkatopic.SetupGated,
		dbaasmysqldatabase.SetupGated,
		dbaasmysqldatastore.SetupGated,
		dbaasopensearchdatastore.SetupGated,
		dbaaspostgresqldatabase.SetupGated,
		dbaaspostgresqldatastore.SetupGated,
		dbaaspostgresqlextension.SetupGated,
		dbaaspostgresqllogicalreplicationslot.SetupGated,
		dbaasprometheusmetrictoken.SetupGated,
		dbaasredisdatastore.SetupGated,
		dbaasuser.SetupGated,
		dedicatedprivatesubnet.SetupGated,
		dedicatedserver.SetupGated,
		dedicatedsshkey.SetupGated,
		dnsrrset.SetupGated,
		dnszone.SetupGated,
		filestorageshare.SetupGated,
		filestorageshareaccess.SetupGated,
		globalrouter.SetupGated,
		globalrouterdedicatednetwork.SetupGated,
		globalrouterdedicatedsubnet.SetupGated,
		globalrouterstaticroute.SetupGated,
		globalroutervpcnetwork.SetupGated,
		globalroutervpcsubnet.SetupGated,
		iamgroup.SetupGated,
		iamgroupmembership.SetupGated,
		iamoidcfederation.SetupGated,
		iamoidcfederationgroupmappings.SetupGated,
		iams3credentials.SetupGated,
		iamsamlfederation.SetupGated,
		iamsamlfederationcertificate.SetupGated,
		iamsamlfederationgroupmappings.SetupGated,
		iamserviceuser.SetupGated,
		iamuser.SetupGated,
		mkscluster.SetupGated,
		mksnodegroup.SetupGated,
		privatednsservice.SetupGated,
		privatednszone.SetupGated,
		secretsmanagercertificate.SetupGated,
		secretsmanagersecret.SetupGated,
		vpcfloatingip.SetupGated,
		vpcfloatingipassociation.SetupGated,
		vpckeypair.SetupGated,
		vpclicense.SetupGated,
		vpcnetwork.SetupGated,
		vpcnetworksubnet.SetupGated,
		vpcnetworksubnetroute.SetupGated,
		vpcport.SetupGated,
		vpcportforwarding.SetupGated,
		vpcportsecuritygroupassociation.SetupGated,
		vpcproject.SetupGated,
		vpcpublicport.SetupGated,
		vpcpublicsubnet.SetupGated,
		vpcrbacpolicy.SetupGated,
		vpcrouter.SetupGated,
		vpcrouterinterface.SetupGated,
		vpcrouterroute.SetupGated,
		vpcrouterroutes.SetupGated,
		vpcsecuritygroup.SetupGated,
		vpcsecuritygrouprule.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		providerconfig.SetupWebhookWithManager,
		cloudbackupplan.SetupWebhookWithManager,
		computeimage.SetupWebhookWithManager,
		computeimageaccess.SetupWebhookWithManager,
		computeimageaccessaccept.SetupWebhookWithManager,
		computevolume.SetupWebhookWithManager,
		containerregistry.SetupWebhookWithManager,
		containerregistrytoken.SetupWebhookWithManager,
		dbaasclickhousedatastore.SetupWebhookWithManager,
		dbaasclickhouseshardgroup.SetupWebhookWithManager,
		dbaasfirewall.SetupWebhookWithManager,
		dbaasgrant.SetupWebhookWithManager,
		dbaaskafkaacl.SetupWebhookWithManager,
		dbaaskafkadatastore.SetupWebhookWithManager,
		dbaaskafkatopic.SetupWebhookWithManager,
		dbaasmysqldatabase.SetupWebhookWithManager,
		dbaasmysqldatastore.SetupWebhookWithManager,
		dbaasopensearchdatastore.SetupWebhookWithManager,
		dbaaspostgresqldatabase.SetupWebhookWithManager,
		dbaaspostgresqldatastore.SetupWebhookWithManager,
		dbaaspostgresqlextension.SetupWebhookWithManager,
		dbaaspostgresqllogicalreplicationslot.SetupWebhookWithManager,
		dbaasprometheusmetrictoken.SetupWebhookWithManager,
		dbaasredisdatastore.SetupWebhookWithManager,
		dbaasuser.SetupWebhookWithManager,
		dedicatedprivatesubnet.SetupWebhookWithManager,
		dedicatedserver.SetupWebhookWithManager,
		dedicatedsshkey.SetupWebhookWithManager,
		dnsrrset.SetupWebhookWithManager,
		dnszone.SetupWebhookWithManager,
		filestorageshare.SetupWebhookWithManager,
		filestorageshareaccess.SetupWebhookWithManager,
		globalrouter.SetupWebhookWithManager,
		globalrouterdedicatednetwork.SetupWebhookWithManager,
		globalrouterdedicatedsubnet.SetupWebhookWithManager,
		globalrouterstaticroute.SetupWebhookWithManager,
		globalroutervpcnetwork.SetupWebhookWithManager,
		globalroutervpcsubnet.SetupWebhookWithManager,
		iamgroup.SetupWebhookWithManager,
		iamgroupmembership.SetupWebhookWithManager,
		iamoidcfederation.SetupWebhookWithManager,
		iamoidcfederationgroupmappings.SetupWebhookWithManager,
		iams3credentials.SetupWebhookWithManager,
		iamsamlfederation.SetupWebhookWithManager,
		iamsamlfederationcertificate.SetupWebhookWithManager,
		iamsamlfederationgroupmappings.SetupWebhookWithManager,
		iamserviceuser.SetupWebhookWithManager,
		iamuser.SetupWebhookWithManager,
		mkscluster.SetupWebhookWithManager,
		mksnodegroup.SetupWebhookWithManager,
		privatednsservice.SetupWebhookWithManager,
		privatednszone.SetupWebhookWithManager,
		secretsmanagercertificate.SetupWebhookWithManager,
		secretsmanagersecret.SetupWebhookWithManager,
		vpcfloatingip.SetupWebhookWithManager,
		vpcfloatingipassociation.SetupWebhookWithManager,
		vpckeypair.SetupWebhookWithManager,
		vpclicense.SetupWebhookWithManager,
		vpcnetwork.SetupWebhookWithManager,
		vpcnetworksubnet.SetupWebhookWithManager,
		vpcnetworksubnetroute.SetupWebhookWithManager,
		vpcport.SetupWebhookWithManager,
		vpcportforwarding.SetupWebhookWithManager,
		vpcportsecuritygroupassociation.SetupWebhookWithManager,
		vpcproject.SetupWebhookWithManager,
		vpcpublicport.SetupWebhookWithManager,
		vpcpublicsubnet.SetupWebhookWithManager,
		vpcrbacpolicy.SetupWebhookWithManager,
		vpcrouter.SetupWebhookWithManager,
		vpcrouterinterface.SetupWebhookWithManager,
		vpcrouterroute.SetupWebhookWithManager,
		vpcrouterroutes.SetupWebhookWithManager,
		vpcsecuritygroup.SetupWebhookWithManager,
		vpcsecuritygrouprule.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
