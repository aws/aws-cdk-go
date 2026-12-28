package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a user profile.
//
// A user profile represents a single user within a domain, and is the main way to reference a "person" for the purposes of sharing, reporting, and other user-oriented features. This entity is created when a user onboards to Amazon SageMaker Studio. If an administrator invites a person by email or imports them from SSO , a user profile is automatically created. A user profile is the primary holder of settings for an individual user and has a reference to the user's private Amazon Elastic File System (EFS) home directory.
//
// > If you're using SSO authentication, a user in SSO , or a group in SSO containing that user, must be assigned to the Amazon SageMaker Studio application from the SSO Console to create a user profile. For more information about application assignment, see [Assign user access](https://docs.aws.amazon.com/singlesignon/latest/userguide/assignuserstoapp.html) . After assignment is complete, a user profile can be created for that user in SSO with AWS CloudFormation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnUserProfilePropsMixin = new sagemaker.CfnUserProfilePropsMixin({
//     domainId: 'domainId',
//     singleSignOnUserIdentifier: 'singleSignOnUserIdentifier',
//     singleSignOnUserValue: 'singleSignOnUserValue',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     userProfileName: 'userProfileName',
//     userSettings: {
//       autoMountHomeEfs: 'autoMountHomeEfs',
//       codeEditorAppSettings: {
//         appLifecycleManagement: {
//           idleSettings: {
//             idleTimeoutInMinutes: 123,
//             lifecycleManagement: 'lifecycleManagement',
//             maxIdleTimeoutInMinutes: 123,
//             minIdleTimeoutInMinutes: 123,
//           },
//         },
//         builtInLifecycleConfigArn: 'builtInLifecycleConfigArn',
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
//       customFileSystemConfigs: [{
//         efsFileSystemConfig: {
//           fileSystemId: 'fileSystemId',
//           fileSystemPath: 'fileSystemPath',
//         },
//         fSxLustreFileSystemConfig: {
//           fileSystemId: 'fileSystemId',
//           fileSystemPath: 'fileSystemPath',
//         },
//         s3FileSystemConfig: {
//           mountPath: 'mountPath',
//           s3Uri: 's3Uri',
//         },
//       }],
//       customPosixUserConfig: {
//         gid: 123,
//         uid: 123,
//       },
//       defaultLandingUri: 'defaultLandingUri',
//       executionRole: 'executionRole',
//       jupyterLabAppSettings: {
//         appLifecycleManagement: {
//           idleSettings: {
//             idleTimeoutInMinutes: 123,
//             lifecycleManagement: 'lifecycleManagement',
//             maxIdleTimeoutInMinutes: 123,
//             minIdleTimeoutInMinutes: 123,
//           },
//         },
//         builtInLifecycleConfigArn: 'builtInLifecycleConfigArn',
//         codeRepositories: [{
//           repositoryUrl: 'repositoryUrl',
//         }],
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
//         emrSettings: {
//           assumableRoleArns: ['assumableRoleArns'],
//           executionRoleArns: ['executionRoleArns'],
//         },
//         lifecycleConfigArns: ['lifecycleConfigArns'],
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
//       rStudioServerProAppSettings: {
//         accessStatus: 'accessStatus',
//         userGroup: 'userGroup',
//       },
//       securityGroups: ['securityGroups'],
//       sharingSettings: {
//         notebookOutputOption: 'notebookOutputOption',
//         s3KmsKeyId: 's3KmsKeyId',
//         s3OutputPath: 's3OutputPath',
//       },
//       spaceStorageSettings: {
//         defaultEbsStorageSettings: {
//           defaultEbsVolumeSizeInGb: 123,
//           maximumEbsVolumeSizeInGb: 123,
//         },
//       },
//       studioWebPortal: 'studioWebPortal',
//       studioWebPortalSettings: {
//         hiddenAppTypes: ['hiddenAppTypes'],
//         hiddenInstanceTypes: ['hiddenInstanceTypes'],
//         hiddenMlTools: ['hiddenMlTools'],
//         hiddenSageMakerImageVersionAliases: [{
//           sageMakerImageName: 'sageMakerImageName',
//           versionAliases: ['versionAliases'],
//         }],
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html
//
type CfnUserProfilePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnUserProfileMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnUserProfilePropsMixin
type jsiiProxy_CfnUserProfilePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnUserProfilePropsMixin) Props() *CfnUserProfileMixinProps {
	var returns *CfnUserProfileMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnUserProfilePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::UserProfile`.
func NewCfnUserProfilePropsMixin(props *CfnUserProfileMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnUserProfilePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnUserProfilePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnUserProfilePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnUserProfilePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::UserProfile`.
func NewCfnUserProfilePropsMixin_Override(c CfnUserProfilePropsMixin, props *CfnUserProfileMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnUserProfilePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnUserProfilePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnUserProfilePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnUserProfilePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnUserProfilePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnUserProfilePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnUserProfilePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnUserProfilePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

