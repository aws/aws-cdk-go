package awssagemaker


// A collection of space settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const spaceSettingsProperty: sagemaker.CfnSpacePropsMixin.SpaceSettingsProperty = {
//     appType: 'appType',
//     codeEditorAppSettings: {
//       appLifecycleManagement: {
//         idleSettings: {
//           idleTimeoutInMinutes: 123,
//         },
//       },
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//     },
//     customFileSystems: [{
//       efsFileSystem: {
//         fileSystemId: 'fileSystemId',
//       },
//       fSxLustreFileSystem: {
//         fileSystemId: 'fileSystemId',
//       },
//       s3FileSystem: {
//         s3Uri: 's3Uri',
//       },
//     }],
//     jupyterLabAppSettings: {
//       appLifecycleManagement: {
//         idleSettings: {
//           idleTimeoutInMinutes: 123,
//         },
//       },
//       codeRepositories: [{
//         repositoryUrl: 'repositoryUrl',
//       }],
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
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
//     remoteAccess: 'remoteAccess',
//     spaceManagedResources: 'spaceManagedResources',
//     spaceStorageSettings: {
//       ebsStorageSettings: {
//         ebsVolumeSizeInGb: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html
//
type CfnSpacePropsMixin_SpaceSettingsProperty struct {
	// The type of app created within the space.
	//
	// If using the [UpdateSpace](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_UpdateSpace.html) API, you can't change the app type of your space by specifying a different value for this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-apptype
	//
	AppType *string `field:"optional" json:"appType" yaml:"appType"`
	// The Code Editor application settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-codeeditorappsettings
	//
	CodeEditorAppSettings interface{} `field:"optional" json:"codeEditorAppSettings" yaml:"codeEditorAppSettings"`
	// A file system, created by you, that you assign to a space for an Amazon SageMaker AI Domain.
	//
	// Permitted users can access this file system in Amazon SageMaker AI Studio.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-customfilesystems
	//
	CustomFileSystems interface{} `field:"optional" json:"customFileSystems" yaml:"customFileSystems"`
	// The settings for the JupyterLab application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-jupyterlabappsettings
	//
	JupyterLabAppSettings interface{} `field:"optional" json:"jupyterLabAppSettings" yaml:"jupyterLabAppSettings"`
	// The JupyterServer app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-jupyterserverappsettings
	//
	JupyterServerAppSettings interface{} `field:"optional" json:"jupyterServerAppSettings" yaml:"jupyterServerAppSettings"`
	// The KernelGateway app settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-kernelgatewayappsettings
	//
	KernelGatewayAppSettings interface{} `field:"optional" json:"kernelGatewayAppSettings" yaml:"kernelGatewayAppSettings"`
	// A setting that enables or disables remote access for a SageMaker space.
	//
	// When enabled, this allows you to connect to the remote space from your local IDE.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-remoteaccess
	//
	RemoteAccess *string `field:"optional" json:"remoteAccess" yaml:"remoteAccess"`
	// If you enable this option, SageMaker AI creates the following resources on your behalf when you create the space:.
	//
	// - The user profile that possesses the space.
	// - The app that the space contains.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-spacemanagedresources
	//
	SpaceManagedResources *string `field:"optional" json:"spaceManagedResources" yaml:"spaceManagedResources"`
	// The storage settings for a space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesettings.html#cfn-sagemaker-space-spacesettings-spacestoragesettings
	//
	SpaceStorageSettings interface{} `field:"optional" json:"spaceStorageSettings" yaml:"spaceStorageSettings"`
}

