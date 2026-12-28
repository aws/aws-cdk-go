package awsworkspaces


// Describes the self-service permissions for a directory.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   const selfservicePermissionsProperty: workspaces.CfnDirectoryPropsMixin.SelfservicePermissionsProperty = {
//     changeComputeType: 'changeComputeType',
//     increaseVolumeSize: 'increaseVolumeSize',
//     rebuildWorkspace: 'rebuildWorkspace',
//     restartWorkspace: 'restartWorkspace',
//     switchRunningMode: 'switchRunningMode',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html
//
type CfnDirectoryPropsMixin_SelfservicePermissionsProperty struct {
	// Specifies whether users can change the compute type (bundle) for their WorkSpace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html#cfn-workspaces-directory-selfservicepermissions-changecomputetype
	//
	ChangeComputeType *string `field:"optional" json:"changeComputeType" yaml:"changeComputeType"`
	// Specifies whether users can increase the volume size of the drives on their WorkSpace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html#cfn-workspaces-directory-selfservicepermissions-increasevolumesize
	//
	IncreaseVolumeSize *string `field:"optional" json:"increaseVolumeSize" yaml:"increaseVolumeSize"`
	// Specifies whether users can rebuild the operating system of a WorkSpace to its original state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html#cfn-workspaces-directory-selfservicepermissions-rebuildworkspace
	//
	RebuildWorkspace *string `field:"optional" json:"rebuildWorkspace" yaml:"rebuildWorkspace"`
	// Specifies whether users can restart their WorkSpace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html#cfn-workspaces-directory-selfservicepermissions-restartworkspace
	//
	RestartWorkspace *string `field:"optional" json:"restartWorkspace" yaml:"restartWorkspace"`
	// Specifies whether users can switch the running mode of their WorkSpace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-selfservicepermissions.html#cfn-workspaces-directory-selfservicepermissions-switchrunningmode
	//
	SwitchRunningMode *string `field:"optional" json:"switchRunningMode" yaml:"switchRunningMode"`
}

