package awssagemaker


// The default settings for shared spaces that users create in the domain.
//
// SageMaker applies these settings only to shared spaces. It doesn't apply them to private spaces.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const defaultSpaceSettingsProperty: sagemaker.CfnDomainPropsMixin.DefaultSpaceSettingsProperty = {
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
//     securityGroups: ['securityGroups'],
//     spaceStorageSettings: {
//       defaultEbsStorageSettings: {
//         defaultEbsVolumeSizeInGb: 123,
//         maximumEbsVolumeSizeInGb: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html
//
type CfnDomainPropsMixin_DefaultSpaceSettingsProperty struct {
	// The settings for assigning a custom file system to a domain.
	//
	// Permitted users can access this file system in Amazon SageMaker AI Studio.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-customfilesystemconfigs
	//
	CustomFileSystemConfigs interface{} `field:"optional" json:"customFileSystemConfigs" yaml:"customFileSystemConfigs"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-customposixuserconfig
	//
	CustomPosixUserConfig interface{} `field:"optional" json:"customPosixUserConfig" yaml:"customPosixUserConfig"`
	// The ARN of the execution role for the space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-executionrole
	//
	ExecutionRole *string `field:"optional" json:"executionRole" yaml:"executionRole"`
	// The JupyterLab app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-jupyterlabappsettings
	//
	JupyterLabAppSettings interface{} `field:"optional" json:"jupyterLabAppSettings" yaml:"jupyterLabAppSettings"`
	// The JupyterServer app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-jupyterserverappsettings
	//
	JupyterServerAppSettings interface{} `field:"optional" json:"jupyterServerAppSettings" yaml:"jupyterServerAppSettings"`
	// The KernelGateway app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-kernelgatewayappsettings
	//
	KernelGatewayAppSettings interface{} `field:"optional" json:"kernelGatewayAppSettings" yaml:"kernelGatewayAppSettings"`
	// The security group IDs for the Amazon VPC that the space uses for communication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-securitygroups
	//
	SecurityGroups *[]*string `field:"optional" json:"securityGroups" yaml:"securityGroups"`
	// Default storage settings for a space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacesettings.html#cfn-sagemaker-domain-defaultspacesettings-spacestoragesettings
	//
	SpaceStorageSettings interface{} `field:"optional" json:"spaceStorageSettings" yaml:"spaceStorageSettings"`
}

