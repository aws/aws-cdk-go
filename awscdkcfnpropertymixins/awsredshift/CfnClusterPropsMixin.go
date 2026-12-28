package awsredshift

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsredshift/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a cluster. A *cluster* is a fully managed data warehouse that consists of a set of compute nodes.
//
// To create a cluster in Virtual Private Cloud (VPC), you must provide a cluster subnet group name. The cluster subnet group identifies the subnets of your VPC that Amazon Redshift uses when creating the cluster. For more information about managing clusters, go to [Amazon Redshift Clusters](https://docs.aws.amazon.com/redshift/latest/mgmt/working-with-clusters.html) in the *Amazon Redshift Cluster Management Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshift as redshift } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const namespaceResourcePolicy: any;
//   const cfnClusterPropsMixin = new redshift.CfnClusterPropsMixin({
//     allowVersionUpgrade: false,
//     aquaConfigurationStatus: 'aquaConfigurationStatus',
//     automatedSnapshotRetentionPeriod: 123,
//     availabilityZone: 'availabilityZone',
//     availabilityZoneRelocation: false,
//     availabilityZoneRelocationStatus: 'availabilityZoneRelocationStatus',
//     classic: false,
//     clusterIdentifier: 'clusterIdentifier',
//     clusterParameterGroupName: 'clusterParameterGroupName',
//     clusterSecurityGroups: ['clusterSecurityGroups'],
//     clusterSubnetGroupName: 'clusterSubnetGroupName',
//     clusterType: 'clusterType',
//     clusterVersion: 'clusterVersion',
//     dbName: 'dbName',
//     deferMaintenance: false,
//     deferMaintenanceDuration: 123,
//     deferMaintenanceEndTime: 'deferMaintenanceEndTime',
//     deferMaintenanceStartTime: 'deferMaintenanceStartTime',
//     destinationRegion: 'destinationRegion',
//     elasticIp: 'elasticIp',
//     encrypted: false,
//     endpoint: {
//       address: 'address',
//       port: 'port',
//     },
//     enhancedVpcRouting: false,
//     hsmClientCertificateIdentifier: 'hsmClientCertificateIdentifier',
//     hsmConfigurationIdentifier: 'hsmConfigurationIdentifier',
//     iamRoles: ['iamRoles'],
//     kmsKeyId: 'kmsKeyId',
//     loggingProperties: {
//       bucketName: 'bucketName',
//       logDestinationType: 'logDestinationType',
//       logExports: ['logExports'],
//       s3KeyPrefix: 's3KeyPrefix',
//     },
//     maintenanceTrackName: 'maintenanceTrackName',
//     manageMasterPassword: false,
//     manualSnapshotRetentionPeriod: 123,
//     masterPasswordSecretKmsKeyId: 'masterPasswordSecretKmsKeyId',
//     masterUsername: 'masterUsername',
//     masterUserPassword: 'masterUserPassword',
//     multiAz: false,
//     namespaceResourcePolicy: namespaceResourcePolicy,
//     nodeType: 'nodeType',
//     numberOfNodes: 123,
//     ownerAccount: 'ownerAccount',
//     port: 123,
//     preferredMaintenanceWindow: 'preferredMaintenanceWindow',
//     publiclyAccessible: false,
//     resourceAction: 'resourceAction',
//     revisionTarget: 'revisionTarget',
//     rotateEncryptionKey: false,
//     snapshotClusterIdentifier: 'snapshotClusterIdentifier',
//     snapshotCopyGrantName: 'snapshotCopyGrantName',
//     snapshotCopyManual: false,
//     snapshotCopyRetentionPeriod: 123,
//     snapshotIdentifier: 'snapshotIdentifier',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vpcSecurityGroupIds: ['vpcSecurityGroupIds'],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshift-cluster.html
//
type CfnClusterPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnClusterMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnClusterPropsMixin
type jsiiProxy_CfnClusterPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnClusterPropsMixin) Props() *CfnClusterMixinProps {
	var returns *CfnClusterMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnClusterPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Redshift::Cluster`.
func NewCfnClusterPropsMixin(props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnClusterPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnClusterPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnClusterPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshift.CfnClusterPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Redshift::Cluster`.
func NewCfnClusterPropsMixin_Override(c CfnClusterPropsMixin, props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshift.CfnClusterPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnClusterPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnClusterPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_redshift.CfnClusterPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnClusterPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_redshift.CfnClusterPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnClusterPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnClusterPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

