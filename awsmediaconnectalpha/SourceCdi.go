package awsmediaconnectalpha


// Configuration for CDI.
//
// Example:
//   var stack Stack
//   var role IRole
//   var securityGroup ISecurityGroup
//   var subnet ISubnet
//
//
//   efaInterface := awsmediaconnectalpha.VpcInterface_Define(&VpcInterfaceDefineProps{
//   	VpcInterfaceName: jsii.String("efa-interface"),
//   	Role: role,
//   	SecurityGroups: &[]ISecurityGroup{
//   		securityGroup,
//   	},
//   	Subnet: subnet,
//   	NetworkInterfaceType: awsmediaconnectalpha.NetworkInterface_EFA(),
//   })
//
//   videoStream := awsmediaconnectalpha.MediaStream_Video(&MediaStreamVideo{
//   	MediaStreamId: jsii.Number(1),
//   	MediaStreamName: jsii.String("video"),
//   	VideoFormat: awsmediaconnectalpha.MediaVideoFormat_HD_1080P(),
//   	Fmtp: &FmtpVideo{
//   		ExactFramerate: awsmediaconnectalpha.Framerate_FPS_29_97(),
//   		Par: awsmediaconnectalpha.PixelAspectRatio_SQUARE(),
//   	},
//   })
//
//   flow := awsmediaconnectalpha.NewFlow(stack, jsii.String("MyCdiFlow"), &FlowProps{
//   	FlowSize: awsmediaconnectalpha.FlowSize_LARGE_4X(),
//   	 // Required for CDI and JPEG XS
//   	VpcInterfaces: &[]VpcInterfaceConfig{
//   		efaInterface,
//   	},
//   	MediaStreams: &[]MediaStream{
//   		videoStream,
//   	},
//   	Source: awsmediaconnectalpha.SourceConfiguration_Cdi(&SourceCdi{
//   		FlowSourceName: jsii.String("cdi-source"),
//   		VpcInterface: efaInterface,
//   		Port: jsii.Number(5000),
//   		MaxSyncBuffer: jsii.Number(100),
//   		MediaStreamSourceConfigurations: &[]MediaStreamSourceConfigurationCdi{
//   			&MediaStreamSourceConfigurationCdi{
//   				Encoding: awsmediaconnectalpha.Encoding_RAW(),
//   				MediaStream: videoStream,
//   			},
//   		},
//   	}),
//   })
//
// Experimental.
type SourceCdi struct {
	// The size of the buffer (in ms) to use to sync incoming source data.
	//
	// Required by the MediaConnect service for CDI sources.
	// Experimental.
	MaxSyncBuffer *float64 `field:"required" json:"maxSyncBuffer" yaml:"maxSyncBuffer"`
	// The media stream that is associated with the source, and the parameters for that association.
	// Experimental.
	MediaStreamSourceConfigurations *[]*MediaStreamSourceConfigurationCdi `field:"required" json:"mediaStreamSourceConfigurations" yaml:"mediaStreamSourceConfigurations"`
	// The port that the flow will be listening on for incoming content.
	// Experimental.
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// The VPC interface attachment to use for this bridge source.
	// Experimental.
	VpcInterface *VpcInterfaceConfig `field:"required" json:"vpcInterface" yaml:"vpcInterface"`
	// The name of the source.
	// Default: - a name is generated automatically.
	//
	// Experimental.
	FlowSourceName *string `field:"optional" json:"flowSourceName" yaml:"flowSourceName"`
}

