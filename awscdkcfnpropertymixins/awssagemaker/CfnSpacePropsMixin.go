package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a private space or a space used for real time collaboration in a domain.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnSpacePropsMixin = new sagemaker.CfnSpacePropsMixin({
//     domainId: 'domainId',
//     ownershipSettings: {
//       ownerUserProfileName: 'ownerUserProfileName',
//     },
//     spaceDisplayName: 'spaceDisplayName',
//     spaceName: 'spaceName',
//     spaceSettings: {
//       appType: 'appType',
//       codeEditorAppSettings: {
//         appLifecycleManagement: {
//           idleSettings: {
//             idleTimeoutInMinutes: 123,
//           },
//         },
//         defaultResourceSpec: {
//           instanceType: 'instanceType',
//           lifecycleConfigArn: 'lifecycleConfigArn',
//           sageMakerImageArn: 'sageMakerImageArn',
//           sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//           trainingPlanArn: 'trainingPlanArn',
//         },
//       },
//       customFileSystems: [{
//         efsFileSystem: {
//           fileSystemId: 'fileSystemId',
//         },
//         fSxLustreFileSystem: {
//           fileSystemId: 'fileSystemId',
//         },
//         s3FileSystem: {
//           s3Uri: 's3Uri',
//         },
//       }],
//       jupyterLabAppSettings: {
//         appLifecycleManagement: {
//           idleSettings: {
//             idleTimeoutInMinutes: 123,
//           },
//         },
//         codeRepositories: [{
//           repositoryUrl: 'repositoryUrl',
//         }],
//         defaultResourceSpec: {
//           instanceType: 'instanceType',
//           lifecycleConfigArn: 'lifecycleConfigArn',
//           sageMakerImageArn: 'sageMakerImageArn',
//           sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//           trainingPlanArn: 'trainingPlanArn',
//         },
//       },
//       jupyterServerAppSettings: {
//         defaultResourceSpec: {
//           instanceType: 'instanceType',
//           lifecycleConfigArn: 'lifecycleConfigArn',
//           sageMakerImageArn: 'sageMakerImageArn',
//           sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//           trainingPlanArn: 'trainingPlanArn',
//         },
//         lifecycleConfigArns: ['lifecycleConfigArns'],
//       },
//       kernelGatewayAppSettings: {
//         customImages: [{
//           appImageConfigName: 'appImageConfigName',
//           imageName: 'imageName',
//           imageVersionNumber: 123,
//         }],
//         defaultResourceSpec: {
//           instanceType: 'instanceType',
//           lifecycleConfigArn: 'lifecycleConfigArn',
//           sageMakerImageArn: 'sageMakerImageArn',
//           sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//           trainingPlanArn: 'trainingPlanArn',
//         },
//         lifecycleConfigArns: ['lifecycleConfigArns'],
//       },
//       remoteAccess: 'remoteAccess',
//       spaceManagedResources: 'spaceManagedResources',
//       spaceStorageSettings: {
//         ebsStorageSettings: {
//           ebsVolumeSizeInGb: 123,
//         },
//       },
//     },
//     spaceSharingSettings: {
//       sharingType: 'sharingType',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-space.html
//
type CfnSpacePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSpaceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSpacePropsMixin
type jsiiProxy_CfnSpacePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSpacePropsMixin) Props() *CfnSpaceMixinProps {
	var returns *CfnSpaceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSpacePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::Space`.
func NewCfnSpacePropsMixin(props *CfnSpaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSpacePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSpacePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSpacePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::Space`.
func NewCfnSpacePropsMixin_Override(c CfnSpacePropsMixin, props *CfnSpaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSpacePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSpacePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSpacePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnSpacePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSpacePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSpacePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

