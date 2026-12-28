package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a `Domain` .
//
// A domain consists of an associated Amazon Elastic File System volume, a list of authorized users, and a variety of security, application, policy, and Amazon Virtual Private Cloud (VPC) configurations. Users within a domain can share notebook files and other artifacts with each other.
//
// *EFS storage*
//
// When a domain is created, an EFS volume is created for use by all of the users within the domain. Each user receives a private home directory within the EFS volume for notebooks, Git repositories, and data files.
//
// SageMaker AI uses the AWS Key Management Service ( AWS KMS) to encrypt the EFS volume attached to the domain with an AWS managed key by default. For more control, you can specify a customer managed key. For more information, see [Protect Data at Rest Using Encryption](https://docs.aws.amazon.com/sagemaker/latest/dg/encryption-at-rest.html) .
//
// *VPC configuration*
//
// All traffic between the domain and the Amazon EFS volume is through the specified VPC and subnets. For other traffic, you can specify the `AppNetworkAccessType` parameter. `AppNetworkAccessType` corresponds to the network access type that you choose when you onboard to the domain. The following options are available:
//
// - `PublicInternetOnly` - Non-EFS traffic goes through a VPC managed by Amazon SageMaker AI, which allows internet access. This is the default value.
// - `VpcOnly` - All traffic is through the specified VPC and subnets. Internet access is disabled by default. To allow internet access, you must specify a NAT gateway.
//
// When internet access is disabled, you won't be able to run a Amazon SageMaker AI Studio notebook or to train or host models unless your VPC has an interface endpoint to the SageMaker AI API and runtime or a NAT gateway and your security groups allow outbound connections.
//
// > NFS traffic over TCP on port 2049 needs to be allowed in both inbound and outbound rules in order to launch a Amazon SageMaker AI Studio app successfully.
//
// For more information, see [Connect Amazon SageMaker AI Studio Notebooks to Resources in a VPC](https://docs.aws.amazon.com/sagemaker/latest/dg/studio-notebooks-and-internet-access.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnDomainPropsMixin = new sagemaker.CfnDomainPropsMixin({
//     appNetworkAccessType: 'appNetworkAccessType',
//     appSecurityGroupManagement: 'appSecurityGroupManagement',
//     authMode: 'authMode',
//     defaultSpaceSettings: {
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
//       securityGroups: ['securityGroups'],
//       spaceStorageSettings: {
//         defaultEbsStorageSettings: {
//           defaultEbsVolumeSizeInGb: 123,
//           maximumEbsVolumeSizeInGb: 123,
//         },
//       },
//     },
//     defaultUserSettings: {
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
//       rSessionAppSettings: {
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
//     domainName: 'domainName',
//     domainSettings: {
//       dockerSettings: {
//         enableDockerAccess: 'enableDockerAccess',
//         vpcOnlyTrustedAccounts: ['vpcOnlyTrustedAccounts'],
//       },
//       executionRoleIdentityConfig: 'executionRoleIdentityConfig',
//       ipAddressType: 'ipAddressType',
//       rStudioServerProDomainSettings: {
//         defaultResourceSpec: {
//           instanceType: 'instanceType',
//           lifecycleConfigArn: 'lifecycleConfigArn',
//           sageMakerImageArn: 'sageMakerImageArn',
//           sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//           trainingPlanArn: 'trainingPlanArn',
//         },
//         domainExecutionRoleArn: 'domainExecutionRoleArn',
//         rStudioConnectUrl: 'rStudioConnectUrl',
//         rStudioPackageManagerUrl: 'rStudioPackageManagerUrl',
//       },
//       securityGroupIds: ['securityGroupIds'],
//       unifiedStudioSettings: {
//         domainAccountId: 'domainAccountId',
//         domainId: 'domainId',
//         domainRegion: 'domainRegion',
//         environmentId: 'environmentId',
//         projectId: 'projectId',
//         projectS3Path: 'projectS3Path',
//         studioWebPortalAccess: 'studioWebPortalAccess',
//       },
//     },
//     homeEfsFileSystemCreation: 'homeEfsFileSystemCreation',
//     kmsKeyId: 'kmsKeyId',
//     subnetIds: ['subnetIds'],
//     tagPropagation: 'tagPropagation',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vpcId: 'vpcId',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html
//
type CfnDomainPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDomainMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDomainPropsMixin
type jsiiProxy_CfnDomainPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDomainPropsMixin) Props() *CfnDomainMixinProps {
	var returns *CfnDomainMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDomainPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::Domain`.
func NewCfnDomainPropsMixin(props *CfnDomainMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDomainPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDomainPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDomainPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDomainPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::Domain`.
func NewCfnDomainPropsMixin_Override(c CfnDomainPropsMixin, props *CfnDomainMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDomainPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDomainPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDomainPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDomainPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDomainPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDomainPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDomainPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDomainPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

