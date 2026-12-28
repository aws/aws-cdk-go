package awsworkspaces


// The persistent application settings for users in the pool.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   const applicationSettingsProperty: workspaces.CfnWorkspacesPoolPropsMixin.ApplicationSettingsProperty = {
//     settingsGroup: 'settingsGroup',
//     status: 'status',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-workspacespool-applicationsettings.html
//
type CfnWorkspacesPoolPropsMixin_ApplicationSettingsProperty struct {
	// The path prefix for the S3 bucket where users’ persistent application settings are stored.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-workspacespool-applicationsettings.html#cfn-workspaces-workspacespool-applicationsettings-settingsgroup
	//
	SettingsGroup *string `field:"optional" json:"settingsGroup" yaml:"settingsGroup"`
	// Enables or disables persistent application settings for users during their pool sessions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-workspacespool-applicationsettings.html#cfn-workspaces-workspacespool-applicationsettings-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

