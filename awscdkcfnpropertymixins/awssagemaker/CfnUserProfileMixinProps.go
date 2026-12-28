package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnUserProfilePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnUserProfileMixinProps: sagemaker.CfnUserProfileMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html
//
type CfnUserProfileMixinProps struct {
	// The domain ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-domainid
	//
	DomainId interface{} `field:"optional" json:"domainId" yaml:"domainId"`
	// A specifier for the type of value specified in SingleSignOnUserValue.
	//
	// Currently, the only supported value is "UserName". If the Domain's AuthMode is SSO , this field is required. If the Domain's AuthMode is not SSO , this field cannot be specified.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-singlesignonuseridentifier
	//
	SingleSignOnUserIdentifier *string `field:"optional" json:"singleSignOnUserIdentifier" yaml:"singleSignOnUserIdentifier"`
	// The username of the associated AWS Single Sign-On User for this UserProfile.
	//
	// If the Domain's AuthMode is SSO , this field is required, and must match a valid username of a user in your directory. If the Domain's AuthMode is not SSO , this field cannot be specified.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-singlesignonuservalue
	//
	SingleSignOnUserValue *string `field:"optional" json:"singleSignOnUserValue" yaml:"singleSignOnUserValue"`
	// An array of key-value pairs to apply to this resource.
	//
	// Tags that you specify for the User Profile are also added to all apps that the User Profile launches.
	//
	// For more information, see [Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The user profile name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-userprofilename
	//
	UserProfileName *string `field:"optional" json:"userProfileName" yaml:"userProfileName"`
	// A collection of settings that apply to users of Amazon SageMaker Studio.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-userprofile.html#cfn-sagemaker-userprofile-usersettings
	//
	UserSettings interface{} `field:"optional" json:"userSettings" yaml:"userSettings"`
}

