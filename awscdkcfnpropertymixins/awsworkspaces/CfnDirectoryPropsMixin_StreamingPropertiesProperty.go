package awsworkspaces


// Describes the streaming properties.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   const streamingPropertiesProperty: workspaces.CfnDirectoryPropsMixin.StreamingPropertiesProperty = {
//     globalAccelerator: {
//       mode: 'mode',
//       preferredProtocol: 'preferredProtocol',
//     },
//     storageConnectors: [{
//       connectorType: 'connectorType',
//       status: 'status',
//     }],
//     streamingExperiencePreferredProtocol: 'streamingExperiencePreferredProtocol',
//     userSettings: [{
//       action: 'action',
//       maximumLength: 123,
//       permission: 'permission',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-streamingproperties.html
//
type CfnDirectoryPropsMixin_StreamingPropertiesProperty struct {
	// Describes the Global Accelerator for directory.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-streamingproperties.html#cfn-workspaces-directory-streamingproperties-globalaccelerator
	//
	GlobalAccelerator interface{} `field:"optional" json:"globalAccelerator" yaml:"globalAccelerator"`
	// Indicates the storage connector used.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-streamingproperties.html#cfn-workspaces-directory-streamingproperties-storageconnectors
	//
	StorageConnectors interface{} `field:"optional" json:"storageConnectors" yaml:"storageConnectors"`
	// Indicates the type of preferred protocol for the streaming experience.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-streamingproperties.html#cfn-workspaces-directory-streamingproperties-streamingexperiencepreferredprotocol
	//
	StreamingExperiencePreferredProtocol *string `field:"optional" json:"streamingExperiencePreferredProtocol" yaml:"streamingExperiencePreferredProtocol"`
	// Indicates the permission settings associated with the user.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspaces-directory-streamingproperties.html#cfn-workspaces-directory-streamingproperties-usersettings
	//
	UserSettings interface{} `field:"optional" json:"userSettings" yaml:"userSettings"`
}

