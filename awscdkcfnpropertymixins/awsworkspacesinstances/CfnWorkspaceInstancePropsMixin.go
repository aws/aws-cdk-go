package awsworkspacesinstances

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsworkspacesinstances/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::WorkspacesInstances::WorkspaceInstance.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesinstances as workspacesinstances } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnWorkspaceInstancePropsMixin = new workspacesinstances.CfnWorkspaceInstancePropsMixin({
//     managedInstance: {
//       blockDeviceMappings: [{
//         deviceName: 'deviceName',
//         ebs: {
//           encrypted: false,
//           iops: 123,
//           kmsKeyId: 'kmsKeyId',
//           throughput: 123,
//           volumeSize: 123,
//           volumeType: 'volumeType',
//         },
//         noDevice: 'noDevice',
//         virtualName: 'virtualName',
//       }],
//       capacityReservationSpecification: {
//         capacityReservationPreference: 'capacityReservationPreference',
//         capacityReservationTarget: {
//           capacityReservationId: 'capacityReservationId',
//           capacityReservationResourceGroupArn: 'capacityReservationResourceGroupArn',
//         },
//       },
//       cpuOptions: {
//         coreCount: 123,
//         threadsPerCore: 123,
//       },
//       creditSpecification: {
//         cpuCredits: 'cpuCredits',
//       },
//       disableApiStop: false,
//       ebsOptimized: false,
//       enablePrimaryIpv6: false,
//       enclaveOptions: {
//         enabled: false,
//       },
//       hibernationOptions: {
//         configured: false,
//       },
//       iamInstanceProfile: {
//         arn: 'arn',
//         name: 'name',
//       },
//       imageId: 'imageId',
//       instanceType: 'instanceType',
//       ipv6AddressCount: 123,
//       keyName: 'keyName',
//       licenseSpecifications: [{
//         licenseConfigurationArn: 'licenseConfigurationArn',
//       }],
//       maintenanceOptions: {
//         autoRecovery: 'autoRecovery',
//       },
//       metadataOptions: {
//         httpEndpoint: 'httpEndpoint',
//         httpProtocolIpv6: 'httpProtocolIpv6',
//         httpPutResponseHopLimit: 123,
//         httpTokens: 'httpTokens',
//         instanceMetadataTags: 'instanceMetadataTags',
//       },
//       monitoring: {
//         enabled: false,
//       },
//       networkInterfaces: [{
//         description: 'description',
//         deviceIndex: 123,
//         groups: ['groups'],
//         subnetId: 'subnetId',
//       }],
//       networkPerformanceOptions: {
//         bandwidthWeighting: 'bandwidthWeighting',
//       },
//       placement: {
//         availabilityZone: 'availabilityZone',
//         groupId: 'groupId',
//         groupName: 'groupName',
//         partitionNumber: 123,
//         tenancy: 'tenancy',
//       },
//       privateDnsNameOptions: {
//         enableResourceNameDnsAaaaRecord: false,
//         enableResourceNameDnsARecord: false,
//         hostnameType: 'hostnameType',
//       },
//       subnetId: 'subnetId',
//       tagSpecifications: [{
//         resourceType: 'resourceType',
//         tags: [{
//           key: 'key',
//           value: 'value',
//         }],
//       }],
//       userData: 'userData',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesinstances-workspaceinstance.html
//
type CfnWorkspaceInstancePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnWorkspaceInstanceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnWorkspaceInstancePropsMixin
type jsiiProxy_CfnWorkspaceInstancePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnWorkspaceInstancePropsMixin) Props() *CfnWorkspaceInstanceMixinProps {
	var returns *CfnWorkspaceInstanceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnWorkspaceInstancePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::WorkspacesInstances::WorkspaceInstance`.
func NewCfnWorkspaceInstancePropsMixin(props *CfnWorkspaceInstanceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnWorkspaceInstancePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnWorkspaceInstancePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnWorkspaceInstancePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesinstances.CfnWorkspaceInstancePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::WorkspacesInstances::WorkspaceInstance`.
func NewCfnWorkspaceInstancePropsMixin_Override(c CfnWorkspaceInstancePropsMixin, props *CfnWorkspaceInstanceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesinstances.CfnWorkspaceInstancePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnWorkspaceInstancePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnWorkspaceInstancePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_workspacesinstances.CfnWorkspaceInstancePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnWorkspaceInstancePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_workspacesinstances.CfnWorkspaceInstancePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnWorkspaceInstancePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnWorkspaceInstancePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

