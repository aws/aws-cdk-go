package awsworkspaces

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsworkspaces/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::WorkSpaces::Directory.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnDirectoryPropsMixin = new workspaces.CfnDirectoryPropsMixin({
//     activeDirectoryConfig: {
//       domainName: 'domainName',
//       serviceAccountSecretArn: 'serviceAccountSecretArn',
//     },
//     certificateBasedAuthProperties: {
//       certificateAuthorityArn: 'certificateAuthorityArn',
//       status: 'status',
//     },
//     enableSelfService: false,
//     endpointEncryptionMode: 'endpointEncryptionMode',
//     idcInstanceArn: 'idcInstanceArn',
//     ipGroupIds: ['ipGroupIds'],
//     microsoftEntraConfig: {
//       applicationConfigSecretArn: 'applicationConfigSecretArn',
//       tenantId: 'tenantId',
//     },
//     samlProperties: {
//       relayStateParameterName: 'relayStateParameterName',
//       status: 'status',
//       userAccessUrl: 'userAccessUrl',
//     },
//     selfservicePermissions: {
//       changeComputeType: 'changeComputeType',
//       increaseVolumeSize: 'increaseVolumeSize',
//       rebuildWorkspace: 'rebuildWorkspace',
//       restartWorkspace: 'restartWorkspace',
//       switchRunningMode: 'switchRunningMode',
//     },
//     streamingProperties: {
//       globalAccelerator: {
//         mode: 'mode',
//         preferredProtocol: 'preferredProtocol',
//       },
//       storageConnectors: [{
//         connectorType: 'connectorType',
//         status: 'status',
//       }],
//       streamingExperiencePreferredProtocol: 'streamingExperiencePreferredProtocol',
//       userSettings: [{
//         action: 'action',
//         maximumLength: 123,
//         permission: 'permission',
//       }],
//     },
//     subnetIds: ['subnetIds'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tenancy: 'tenancy',
//     userIdentityType: 'userIdentityType',
//     workspaceAccessProperties: {
//       accessEndpointConfig: {
//         accessEndpoints: [{
//           accessEndpointType: 'accessEndpointType',
//           vpcEndpointId: 'vpcEndpointId',
//         }],
//         internetFallbackProtocols: ['internetFallbackProtocols'],
//       },
//       deviceTypeAndroid: 'deviceTypeAndroid',
//       deviceTypeChromeOs: 'deviceTypeChromeOs',
//       deviceTypeIos: 'deviceTypeIos',
//       deviceTypeLinux: 'deviceTypeLinux',
//       deviceTypeOsx: 'deviceTypeOsx',
//       deviceTypeWeb: 'deviceTypeWeb',
//       deviceTypeWindows: 'deviceTypeWindows',
//       deviceTypeWorkSpacesThinClient: 'deviceTypeWorkSpacesThinClient',
//       deviceTypeZeroClient: 'deviceTypeZeroClient',
//     },
//     workspaceCreationProperties: {
//       customSecurityGroupId: 'customSecurityGroupId',
//       defaultOu: 'defaultOu',
//       enableInternetAccess: false,
//       enableMaintenanceMode: false,
//       instanceIamRoleArn: 'instanceIamRoleArn',
//       userEnabledAsLocalAdministrator: false,
//     },
//     workspaceDirectoryDescription: 'workspaceDirectoryDescription',
//     workspaceDirectoryName: 'workspaceDirectoryName',
//     workspaceType: 'workspaceType',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html
//
type CfnDirectoryPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDirectoryMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDirectoryPropsMixin
type jsiiProxy_CfnDirectoryPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDirectoryPropsMixin) Props() *CfnDirectoryMixinProps {
	var returns *CfnDirectoryMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDirectoryPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::WorkSpaces::Directory`.
func NewCfnDirectoryPropsMixin(props *CfnDirectoryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDirectoryPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDirectoryPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDirectoryPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspaces.CfnDirectoryPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::WorkSpaces::Directory`.
func NewCfnDirectoryPropsMixin_Override(c CfnDirectoryPropsMixin, props *CfnDirectoryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspaces.CfnDirectoryPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDirectoryPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDirectoryPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_workspaces.CfnDirectoryPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDirectoryPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_workspaces.CfnDirectoryPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDirectoryPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDirectoryPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

