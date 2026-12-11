package awsmedialive


// Properties for defining a `CfnInput`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var tags interface{}
//
//   cfnInputProps := &CfnInputProps{
//   	Destinations: &[]interface{}{
//   		&InputDestinationRequestProperty{
//   			Network: jsii.String("network"),
//   			NetworkRoutes: &[]interface{}{
//   				&InputRequestDestinationRouteProperty{
//   					Cidr: jsii.String("cidr"),
//   					Gateway: jsii.String("gateway"),
//   				},
//   			},
//   			StaticIpAddress: jsii.String("staticIpAddress"),
//   			StreamName: jsii.String("streamName"),
//   		},
//   	},
//   	InputDevices: &[]interface{}{
//   		&InputDeviceSettingsProperty{
//   			Id: jsii.String("id"),
//   		},
//   	},
//   	InputNetworkLocation: jsii.String("inputNetworkLocation"),
//   	InputSecurityGroups: &[]*string{
//   		jsii.String("inputSecurityGroups"),
//   	},
//   	MediaConnectFlows: &[]interface{}{
//   		&MediaConnectFlowRequestProperty{
//   			FlowArn: jsii.String("flowArn"),
//   		},
//   	},
//   	MulticastSettings: &MulticastSettingsCreateRequestProperty{
//   		Sources: &[]interface{}{
//   			&MulticastSourceCreateRequestProperty{
//   				SourceIp: jsii.String("sourceIp"),
//   				Url: jsii.String("url"),
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	RoleArn: jsii.String("roleArn"),
//   	RouterSettings: &RouterSettingsProperty{
//   		Destinations: &[]interface{}{
//   			&RouterDestinationSettingsProperty{
//   				AvailabilityZoneName: jsii.String("availabilityZoneName"),
//
//   				// the properties below are optional
//   				RouterOutputArn: jsii.String("routerOutputArn"),
//   			},
//   		},
//   		EncryptionType: jsii.String("encryptionType"),
//   		SecretArn: jsii.String("secretArn"),
//   	},
//   	SdiSources: &[]*string{
//   		jsii.String("sdiSources"),
//   	},
//   	Smpte2110ReceiverGroupSettings: &Smpte2110ReceiverGroupSettingsProperty{
//   		Smpte2110ReceiverGroups: &[]interface{}{
//   			&Smpte2110ReceiverGroupProperty{
//   				SdpSettings: &Smpte2110ReceiverGroupSdpSettingsProperty{
//   					AncillarySdps: &[]interface{}{
//   						&InputSdpLocationProperty{
//   							MediaIndex: jsii.Number(123),
//   							SdpUrl: jsii.String("sdpUrl"),
//   						},
//   					},
//   					AudioSdps: &[]interface{}{
//   						&InputSdpLocationProperty{
//   							MediaIndex: jsii.Number(123),
//   							SdpUrl: jsii.String("sdpUrl"),
//   						},
//   					},
//   					VideoSdp: &InputSdpLocationProperty{
//   						MediaIndex: jsii.Number(123),
//   						SdpUrl: jsii.String("sdpUrl"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	Sources: &[]interface{}{
//   		&InputSourceRequestProperty{
//   			PasswordParam: jsii.String("passwordParam"),
//   			Url: jsii.String("url"),
//   			Username: jsii.String("username"),
//   		},
//   	},
//   	SrtSettings: &SrtSettingsRequestProperty{
//   		SrtCallerSources: &[]interface{}{
//   			&SrtCallerSourceRequestProperty{
//   				Decryption: &SrtCallerDecryptionRequestProperty{
//   					Algorithm: jsii.String("algorithm"),
//   					PassphraseSecretArn: jsii.String("passphraseSecretArn"),
//   				},
//   				MinimumLatency: jsii.Number(123),
//   				SrtListenerAddress: jsii.String("srtListenerAddress"),
//   				SrtListenerPort: jsii.String("srtListenerPort"),
//   				StreamId: jsii.String("streamId"),
//   			},
//   		},
//   		SrtListenerSettings: &SrtListenerSettingsRequestProperty{
//   			Decryption: &SrtListenerDecryptionRequestProperty{
//   				Algorithm: jsii.String("algorithm"),
//   				PassphraseSecretArn: jsii.String("passphraseSecretArn"),
//   			},
//   			MinimumLatency: jsii.Number(123),
//   			StreamId: jsii.String("streamId"),
//   		},
//   	},
//   	Tags: tags,
//   	Type: jsii.String("type"),
//   	Vpc: &InputVpcRequestProperty{
//   		SecurityGroupIds: &[]*string{
//   			jsii.String("securityGroupIds"),
//   		},
//   		SubnetIds: &[]*string{
//   			jsii.String("subnetIds"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html
//
type CfnInputProps struct {
	// Settings that apply only if the input is a push type of input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-destinations
	//
	Destinations interface{} `field:"optional" json:"destinations" yaml:"destinations"`
	// Settings that apply only if the input is an Elemental Link input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-inputdevices
	//
	InputDevices interface{} `field:"optional" json:"inputDevices" yaml:"inputDevices"`
	// With the introduction of MediaLive Anywhere, a MediaLive input can now exist in two different places: AWS or inside an on-premises datacenter.
	//
	// By default all inputs will continue to be AWS inputs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-inputnetworklocation
	//
	InputNetworkLocation *string `field:"optional" json:"inputNetworkLocation" yaml:"inputNetworkLocation"`
	// The list of input security groups (referenced by IDs) to attach to the input if the input is a push type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-inputsecuritygroups
	//
	InputSecurityGroups *[]*string `field:"optional" json:"inputSecurityGroups" yaml:"inputSecurityGroups"`
	// Settings that apply only if the input is a MediaConnect input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-mediaconnectflows
	//
	MediaConnectFlows interface{} `field:"optional" json:"mediaConnectFlows" yaml:"mediaConnectFlows"`
	// Settings for a Multicast input.
	//
	// Contains a list of multicast Urls and optional source ip addresses.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-multicastsettings
	//
	MulticastSettings interface{} `field:"optional" json:"multicastSettings" yaml:"multicastSettings"`
	// A name for the input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The IAM role for MediaLive to assume when creating a MediaConnect input or Amazon VPC input.
	//
	// This doesn't apply to other types of inputs. The role is identified by its ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// Information about the MediaConnect Router association for this input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-routersettings
	//
	RouterSettings interface{} `field:"optional" json:"routerSettings" yaml:"routerSettings"`
	// SDI Sources for this Input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-sdisources
	//
	SdiSources *[]*string `field:"optional" json:"sdiSources" yaml:"sdiSources"`
	// Configures the sources for the SMPTE 2110 Receiver Group input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-smpte2110receivergroupsettings
	//
	Smpte2110ReceiverGroupSettings interface{} `field:"optional" json:"smpte2110ReceiverGroupSettings" yaml:"smpte2110ReceiverGroupSettings"`
	// Settings that apply only if the input is a pull type of input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-sources
	//
	Sources interface{} `field:"optional" json:"sources" yaml:"sources"`
	// The configured sources for this SRT input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-srtsettings
	//
	SrtSettings interface{} `field:"optional" json:"srtSettings" yaml:"srtSettings"`
	// A collection of tags for this input.
	//
	// Each tag is a key-value pair.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-tags
	//
	Tags interface{} `field:"optional" json:"tags" yaml:"tags"`
	// The type for this input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
	// Settings that apply only if the input is an push input where the source is on Amazon VPC.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-medialive-input.html#cfn-medialive-input-vpc
	//
	Vpc interface{} `field:"optional" json:"vpc" yaml:"vpc"`
}

