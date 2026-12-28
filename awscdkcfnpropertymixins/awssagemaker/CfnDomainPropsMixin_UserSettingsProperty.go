package awssagemaker


// A collection of settings that apply to users of Amazon SageMaker Studio.
//
// These settings are specified when the [CreateUserProfile](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_CreateUserProfile.html) API is called, and as `DefaultUserSettings` when the [CreateDomain](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_CreateDomain.html) API is called.
//
// `SecurityGroups` is aggregated when specified in both calls. For all other settings in `UserSettings` , the values specified in `CreateUserProfile` take precedence over those specified in `CreateDomain` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const userSettingsProperty: sagemaker.CfnDomainPropsMixin.UserSettingsProperty = {
//     autoMountHomeEfs: 'autoMountHomeEfs',
//     codeEditorAppSettings: {
//       appLifecycleManagement: {
//         idleSettings: {
//           idleTimeoutInMinutes: 123,
//           lifecycleManagement: 'lifecycleManagement',
//           maxIdleTimeoutInMinutes: 123,
//           minIdleTimeoutInMinutes: 123,
//         },
//       },
//       builtInLifecycleConfigArn: 'builtInLifecycleConfigArn',
//       customImages: [{
//         appImageConfigName: 'appImageConfigName',
//         imageName: 'imageName',
//         imageVersionNumber: 123,
//       }],
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//       lifecycleConfigArns: ['lifecycleConfigArns'],
//     },
//     customFileSystemConfigs: [{
//       efsFileSystemConfig: {
//         fileSystemId: 'fileSystemId',
//         fileSystemPath: 'fileSystemPath',
//       },
//       fSxLustreFileSystemConfig: {
//         fileSystemId: 'fileSystemId',
//         fileSystemPath: 'fileSystemPath',
//       },
//       s3FileSystemConfig: {
//         mountPath: 'mountPath',
//         s3Uri: 's3Uri',
//       },
//     }],
//     customPosixUserConfig: {
//       gid: 123,
//       uid: 123,
//     },
//     defaultLandingUri: 'defaultLandingUri',
//     executionRole: 'executionRole',
//     jupyterLabAppSettings: {
//       appLifecycleManagement: {
//         idleSettings: {
//           idleTimeoutInMinutes: 123,
//           lifecycleManagement: 'lifecycleManagement',
//           maxIdleTimeoutInMinutes: 123,
//           minIdleTimeoutInMinutes: 123,
//         },
//       },
//       builtInLifecycleConfigArn: 'builtInLifecycleConfigArn',
//       codeRepositories: [{
//         repositoryUrl: 'repositoryUrl',
//       }],
//       customImages: [{
//         appImageConfigName: 'appImageConfigName',
//         imageName: 'imageName',
//         imageVersionNumber: 123,
//       }],
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//       lifecycleConfigArns: ['lifecycleConfigArns'],
//     },
//     jupyterServerAppSettings: {
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//       lifecycleConfigArns: ['lifecycleConfigArns'],
//     },
//     kernelGatewayAppSettings: {
//       customImages: [{
//         appImageConfigName: 'appImageConfigName',
//         imageName: 'imageName',
//         imageVersionNumber: 123,
//       }],
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//       lifecycleConfigArns: ['lifecycleConfigArns'],
//     },
//     rSessionAppSettings: {
//       customImages: [{
//         appImageConfigName: 'appImageConfigName',
//         imageName: 'imageName',
//         imageVersionNumber: 123,
//       }],
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//     },
//     rStudioServerProAppSettings: {
//       accessStatus: 'accessStatus',
//       userGroup: 'userGroup',
//     },
//     securityGroups: ['securityGroups'],
//     sharingSettings: {
//       notebookOutputOption: 'notebookOutputOption',
//       s3KmsKeyId: 's3KmsKeyId',
//       s3OutputPath: 's3OutputPath',
//     },
//     spaceStorageSettings: {
//       defaultEbsStorageSettings: {
//         defaultEbsVolumeSizeInGb: 123,
//         maximumEbsVolumeSizeInGb: 123,
//       },
//     },
//     studioWebPortal: 'studioWebPortal',
//     studioWebPortalSettings: {
//       hiddenAppTypes: ['hiddenAppTypes'],
//       hiddenInstanceTypes: ['hiddenInstanceTypes'],
//       hiddenMlTools: ['hiddenMlTools'],
//       hiddenSageMakerImageVersionAliases: [{
//         sageMakerImageName: 'sageMakerImageName',
//         versionAliases: ['versionAliases'],
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html
//
type CfnDomainPropsMixin_UserSettingsProperty struct {
	// Indicates whether auto-mounting of an EFS volume is supported for the user profile.
	//
	// The `DefaultAsDomain` value is only supported for user profiles. Do not use the `DefaultAsDomain` value when setting this parameter for a domain.
	//
	// SageMaker applies this setting only to private spaces that the user creates in the domain. SageMaker doesn't apply this setting to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-automounthomeefs
	//
	AutoMountHomeEfs *string `field:"optional" json:"autoMountHomeEfs" yaml:"autoMountHomeEfs"`
	// The Code Editor application settings.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-codeeditorappsettings
	//
	CodeEditorAppSettings interface{} `field:"optional" json:"codeEditorAppSettings" yaml:"codeEditorAppSettings"`
	// The settings for assigning a custom file system to a user profile.
	//
	// Permitted users can access this file system in Amazon SageMaker AI Studio.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-customfilesystemconfigs
	//
	CustomFileSystemConfigs interface{} `field:"optional" json:"customFileSystemConfigs" yaml:"customFileSystemConfigs"`
	// Details about the POSIX identity that is used for file system operations.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-customposixuserconfig
	//
	CustomPosixUserConfig interface{} `field:"optional" json:"customPosixUserConfig" yaml:"customPosixUserConfig"`
	// The default experience that the user is directed to when accessing the domain. The supported values are:.
	//
	// - `studio::` : Indicates that Studio is the default experience. This value can only be passed if `StudioWebPortal` is set to `ENABLED` .
	// - `app:JupyterServer:` : Indicates that Studio Classic is the default experience.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-defaultlandinguri
	//
	DefaultLandingUri *string `field:"optional" json:"defaultLandingUri" yaml:"defaultLandingUri"`
	// The execution role for the user.
	//
	// SageMaker applies this setting only to private spaces that the user creates in the domain. SageMaker doesn't apply this setting to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-executionrole
	//
	ExecutionRole interface{} `field:"optional" json:"executionRole" yaml:"executionRole"`
	// The settings for the JupyterLab application.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-jupyterlabappsettings
	//
	JupyterLabAppSettings interface{} `field:"optional" json:"jupyterLabAppSettings" yaml:"jupyterLabAppSettings"`
	// The Jupyter server's app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-jupyterserverappsettings
	//
	JupyterServerAppSettings interface{} `field:"optional" json:"jupyterServerAppSettings" yaml:"jupyterServerAppSettings"`
	// The kernel gateway app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-kernelgatewayappsettings
	//
	KernelGatewayAppSettings interface{} `field:"optional" json:"kernelGatewayAppSettings" yaml:"kernelGatewayAppSettings"`
	// A collection of settings that configure the `RSessionGateway` app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-rsessionappsettings
	//
	RSessionAppSettings interface{} `field:"optional" json:"rSessionAppSettings" yaml:"rSessionAppSettings"`
	// A collection of settings that configure user interaction with the `RStudioServerPro` app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-rstudioserverproappsettings
	//
	RStudioServerProAppSettings interface{} `field:"optional" json:"rStudioServerProAppSettings" yaml:"rStudioServerProAppSettings"`
	// The security groups for the Amazon Virtual Private Cloud (VPC) that the domain uses for communication.
	//
	// Optional when the `CreateDomain.AppNetworkAccessType` parameter is set to `PublicInternetOnly` .
	//
	// Required when the `CreateDomain.AppNetworkAccessType` parameter is set to `VpcOnly` , unless specified as part of the `DefaultUserSettings` for the domain.
	//
	// Amazon SageMaker AI adds a security group to allow NFS traffic from Amazon SageMaker AI Studio. Therefore, the number of security groups that you can specify is one less than the maximum number shown.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-securitygroups
	//
	SecurityGroups *[]interface{} `field:"optional" json:"securityGroups" yaml:"securityGroups"`
	// Specifies options for sharing Amazon SageMaker AI Studio notebooks.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-sharingsettings
	//
	SharingSettings interface{} `field:"optional" json:"sharingSettings" yaml:"sharingSettings"`
	// The storage settings for a space.
	//
	// SageMaker applies these settings only to private spaces that the user creates in the domain. SageMaker doesn't apply these settings to shared spaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-spacestoragesettings
	//
	SpaceStorageSettings interface{} `field:"optional" json:"spaceStorageSettings" yaml:"spaceStorageSettings"`
	// Whether the user can access Studio.
	//
	// If this value is set to `DISABLED` , the user cannot access Studio, even if that is the default experience for the domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-studiowebportal
	//
	StudioWebPortal *string `field:"optional" json:"studioWebPortal" yaml:"studioWebPortal"`
	// Studio settings.
	//
	// If these settings are applied on a user level, they take priority over the settings applied on a domain level.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-usersettings.html#cfn-sagemaker-domain-usersettings-studiowebportalsettings
	//
	StudioWebPortalSettings interface{} `field:"optional" json:"studioWebPortalSettings" yaml:"studioWebPortalSettings"`
}

