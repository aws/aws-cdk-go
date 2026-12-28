package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDomainPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnDomainMixinProps: sagemaker.CfnDomainMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html
//
type CfnDomainMixinProps struct {
	// Specifies the VPC used for non-EFS traffic. The default value is `PublicInternetOnly` .
	//
	// - `PublicInternetOnly` - Non-EFS traffic is through a VPC managed by Amazon SageMaker AI , which allows direct internet access
	// - `VpcOnly` - All Studio traffic is through the specified VPC and subnets
	//
	// *Valid Values* : `PublicInternetOnly | VpcOnly`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-appnetworkaccesstype
	//
	AppNetworkAccessType *string `field:"optional" json:"appNetworkAccessType" yaml:"appNetworkAccessType"`
	// The entity that creates and manages the required security groups for inter-app communication in `VpcOnly` mode.
	//
	// Required when `CreateDomain.AppNetworkAccessType` is `VpcOnly` and `DomainSettings.RStudioServerProDomainSettings.DomainExecutionRoleArn` is provided. If setting up the domain for use with RStudio, this value must be set to `Service` .
	//
	// *Allowed Values* : `Service` | `Customer`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-appsecuritygroupmanagement
	//
	AppSecurityGroupManagement *string `field:"optional" json:"appSecurityGroupManagement" yaml:"appSecurityGroupManagement"`
	// The mode of authentication that members use to access the Domain.
	//
	// *Valid Values* : `SSO | IAM`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-authmode
	//
	AuthMode *string `field:"optional" json:"authMode" yaml:"authMode"`
	// The default settings for shared spaces that users create in the domain.
	//
	// SageMaker applies these settings only to shared spaces. It doesn't apply them to private spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-defaultspacesettings
	//
	DefaultSpaceSettings interface{} `field:"optional" json:"defaultSpaceSettings" yaml:"defaultSpaceSettings"`
	// The default user settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-defaultusersettings
	//
	DefaultUserSettings interface{} `field:"optional" json:"defaultUserSettings" yaml:"defaultUserSettings"`
	// The domain name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// A collection of settings that apply to the `SageMaker Domain` .
	//
	// These settings are specified through the `CreateDomain` API call.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-domainsettings
	//
	DomainSettings interface{} `field:"optional" json:"domainSettings" yaml:"domainSettings"`
	// Indicates whether a home EFS file system is created for the domain.
	//
	// Set to Disabled to skip EFS creation and reduce domain creation time.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-homeefsfilesystemcreation
	//
	HomeEfsFileSystemCreation *string `field:"optional" json:"homeEfsFileSystemCreation" yaml:"homeEfsFileSystemCreation"`
	// SageMaker uses AWS KMS to encrypt the EFS volume attached to the Domain with an AWS managed customer master key (CMK) by default.
	//
	// For more control, specify a customer managed CMK.
	//
	// *Length Constraints* : Maximum length of 2048.
	//
	// *Pattern* : `.*`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// The VPC subnets that Studio uses for communication.
	//
	// *Length Constraints* : Maximum length of 32.
	//
	// *Array members* : Minimum number of 1 item. Maximum number of 16 items.
	//
	// *Pattern* : `[-0-9a-zA-Z]+`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-subnetids
	//
	SubnetIds *[]interface{} `field:"optional" json:"subnetIds" yaml:"subnetIds"`
	// Indicates whether the tags added to Domain, User Profile and Space entity is propagated to all SageMaker resources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-tagpropagation
	//
	TagPropagation *string `field:"optional" json:"tagPropagation" yaml:"tagPropagation"`
	// Tags to associated with the Domain.
	//
	// Each tag consists of a key and an optional value. Tag keys must be unique per resource. Tags are searchable using the Search API.
	//
	// Tags that you specify for the Domain are also added to all apps that are launched in the Domain.
	//
	// *Array members* : Minimum number of 0 items. Maximum number of 50 items.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The ID of the Amazon Virtual Private Cloud (Amazon VPC) that Studio uses for communication.
	//
	// *Length Constraints* : Maximum length of 32.
	//
	// *Pattern* : `[-0-9a-zA-Z]+`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-domain.html#cfn-sagemaker-domain-vpcid
	//
	VpcId interface{} `field:"optional" json:"vpcId" yaml:"vpcId"`
}

