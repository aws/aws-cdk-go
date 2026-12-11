package awsmedialive


// Configuration information for an output.
//
// This entity is at the top level in the channel.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   outputDestinationProperty := &OutputDestinationProperty{
//   	Id: jsii.String("id"),
//   	LogicalInterfaceNames: &[]*string{
//   		jsii.String("logicalInterfaceNames"),
//   	},
//   	MediaConnectRouterSettings: &[]interface{}{
//   		&MediaConnectRouterOutputDestinationSettingsProperty{
//   			EncryptionType: jsii.String("encryptionType"),
//   			SecretArn: jsii.String("secretArn"),
//   		},
//   	},
//   	MediaPackageSettings: &[]interface{}{
//   		&MediaPackageOutputDestinationSettingsProperty{
//   			ChannelEndpointId: jsii.String("channelEndpointId"),
//   			ChannelGroup: jsii.String("channelGroup"),
//   			ChannelId: jsii.String("channelId"),
//   			ChannelName: jsii.String("channelName"),
//   			MediaPackageRegionName: jsii.String("mediaPackageRegionName"),
//   		},
//   	},
//   	MultiplexSettings: &MultiplexProgramChannelDestinationSettingsProperty{
//   		MultiplexId: jsii.String("multiplexId"),
//   		ProgramName: jsii.String("programName"),
//   	},
//   	Settings: &[]interface{}{
//   		&OutputDestinationSettingsProperty{
//   			PasswordParam: jsii.String("passwordParam"),
//   			StreamName: jsii.String("streamName"),
//   			Url: jsii.String("url"),
//   			Username: jsii.String("username"),
//   			VirtualSourceAddress: jsii.String("virtualSourceAddress"),
//   		},
//   	},
//   	SrtSettings: &[]interface{}{
//   		&SrtOutputDestinationSettingsProperty{
//   			ConnectionMode: jsii.String("connectionMode"),
//   			EncryptionPassphraseSecretArn: jsii.String("encryptionPassphraseSecretArn"),
//   			ListenerPort: jsii.Number(123),
//   			StreamId: jsii.String("streamId"),
//   			Url: jsii.String("url"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html
//
type CfnChannelPropsMixin_OutputDestinationProperty struct {
	// The ID for this destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-id
	//
	Id *string `field:"optional" json:"id" yaml:"id"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-logicalinterfacenames
	//
	LogicalInterfaceNames *[]*string `field:"optional" json:"logicalInterfaceNames" yaml:"logicalInterfaceNames"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-mediaconnectroutersettings
	//
	MediaConnectRouterSettings interface{} `field:"optional" json:"mediaConnectRouterSettings" yaml:"mediaConnectRouterSettings"`
	// The destination settings for a MediaPackage output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-mediapackagesettings
	//
	MediaPackageSettings interface{} `field:"optional" json:"mediaPackageSettings" yaml:"mediaPackageSettings"`
	// Destination settings for a Multiplex output;
	//
	// one destination for both encoders.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-multiplexsettings
	//
	MultiplexSettings interface{} `field:"optional" json:"multiplexSettings" yaml:"multiplexSettings"`
	// The destination settings for an output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputdestination.html#cfn-medialive-channel-outputdestination-srtsettings
	//
	SrtSettings interface{} `field:"optional" json:"srtSettings" yaml:"srtSettings"`
}

