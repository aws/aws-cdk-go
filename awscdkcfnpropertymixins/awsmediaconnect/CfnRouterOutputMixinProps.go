package awsmediaconnect

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnRouterOutputPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var automatic interface{}
//   var default_ interface{}
//   var immediate interface{}
//   var public_ interface{}
//
//   cfnRouterOutputMixinProps := &CfnRouterOutputMixinProps{
//   	AvailabilityZone: jsii.String("availabilityZone"),
//   	Configuration: &RouterOutputConfigurationProperty{
//   		MediaConnectFlow: &MediaConnectFlowRouterOutputConfigurationProperty{
//   			DestinationTransitEncryption: &FlowTransitEncryptionProperty{
//   				EncryptionKeyConfiguration: &FlowTransitEncryptionKeyConfigurationProperty{
//   					Automatic: automatic,
//   					SecretsManager: &SecretsManagerEncryptionKeyConfigurationProperty{
//   						RoleArn: jsii.String("roleArn"),
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//   				EncryptionKeyType: jsii.String("encryptionKeyType"),
//   			},
//   			FlowArn: jsii.String("flowArn"),
//   			FlowSourceArn: jsii.String("flowSourceArn"),
//   		},
//   		MediaLiveInput: &MediaLiveInputRouterOutputConfigurationProperty{
//   			DestinationTransitEncryption: &MediaLiveTransitEncryptionProperty{
//   				EncryptionKeyConfiguration: &MediaLiveTransitEncryptionKeyConfigurationProperty{
//   					Automatic: automatic,
//   					SecretsManager: &SecretsManagerEncryptionKeyConfigurationProperty{
//   						RoleArn: jsii.String("roleArn"),
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//   				EncryptionKeyType: jsii.String("encryptionKeyType"),
//   			},
//   			MediaLiveInputArn: jsii.String("mediaLiveInputArn"),
//   			MediaLivePipelineId: jsii.String("mediaLivePipelineId"),
//   		},
//   		SourceEndpoint: &SourceEndpointRouterOutputConfigurationProperty{
//   			DestinationTransitEncryption: &EndpointEncryptionConfigurationProperty{
//   				Automatic: automatic,
//   				SecretsManager: &SecretsManagerEndpointEncryptionConfigurationProperty{
//   					EncryptionSecret: &EndpointEncryptionSecretConfigurationProperty{
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   					EncryptionSecretType: jsii.String("encryptionSecretType"),
//   				},
//   			},
//   			DestinationTransitEncryptionType: jsii.String("destinationTransitEncryptionType"),
//   			EndpointLifecycleManagement: jsii.String("endpointLifecycleManagement"),
//   		},
//   		Standard: &StandardRouterOutputConfigurationProperty{
//   			NetworkInterfaceArn: jsii.String("networkInterfaceArn"),
//   			Protocol: jsii.String("protocol"),
//   			ProtocolConfiguration: &RouterOutputProtocolConfigurationProperty{
//   				Rist: &RistRouterOutputConfigurationProperty{
//   					DestinationAddress: jsii.String("destinationAddress"),
//   					DestinationPort: jsii.Number(123),
//   				},
//   				RtmpPush: &RtmpPushRouterOutputConfigurationProperty{
//   					ApplicationName: jsii.String("applicationName"),
//   					DestinationAddress: jsii.String("destinationAddress"),
//   					DestinationPort: jsii.Number(123),
//   					StreamName: jsii.String("streamName"),
//   					TlsEncryption: &TlsEncryptionProperty{
//   						EncryptionConfiguration: &TlsEncryptionConfigurationProperty{
//   							Public: public_,
//   						},
//   						EncryptionType: jsii.String("encryptionType"),
//   					},
//   				},
//   				Rtp: &RtpRouterOutputConfigurationProperty{
//   					DestinationAddress: jsii.String("destinationAddress"),
//   					DestinationPort: jsii.Number(123),
//   					ForwardErrorCorrection: jsii.String("forwardErrorCorrection"),
//   				},
//   				SrtCaller: &SrtCallerRouterOutputConfigurationProperty{
//   					DestinationAddress: jsii.String("destinationAddress"),
//   					DestinationPort: jsii.Number(123),
//   					EncryptionConfiguration: &SrtEncryptionConfigurationProperty{
//   						EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   							RoleArn: jsii.String("roleArn"),
//   							SecretArn: jsii.String("secretArn"),
//   						},
//   					},
//   					MinimumLatencyMilliseconds: jsii.Number(123),
//   					StreamId: jsii.String("streamId"),
//   				},
//   				SrtListener: &SrtListenerRouterOutputConfigurationProperty{
//   					EncryptionConfiguration: &SrtEncryptionConfigurationProperty{
//   						EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   							RoleArn: jsii.String("roleArn"),
//   							SecretArn: jsii.String("secretArn"),
//   						},
//   					},
//   					MinimumLatencyMilliseconds: jsii.Number(123),
//   					Port: jsii.Number(123),
//   				},
//   			},
//   		},
//   	},
//   	FabricConfiguration: &FabricConfigurationProperty{
//   		RecoveryLatencyMode: jsii.String("recoveryLatencyMode"),
//   		SwitchingConfiguration: &FabricSwitchingConfigurationProperty{
//   			Immediate: immediate,
//   			KeyFrame: &KeyFrameFabricSwitchingConfigurationProperty{
//   				KeyFrameWaitMilliseconds: jsii.Number(123),
//   			},
//   		},
//   		SwitchingMode: jsii.String("switchingMode"),
//   	},
//   	MaintenanceConfiguration: &MaintenanceConfigurationProperty{
//   		Default: default_,
//   		PreferredDayTime: &PreferredDayTimeMaintenanceConfigurationProperty{
//   			Day: jsii.String("day"),
//   			Time: jsii.String("time"),
//   		},
//   	},
//   	MaximumBitrate: jsii.Number(123),
//   	Name: jsii.String("name"),
//   	RegionName: jsii.String("regionName"),
//   	RoutingScope: jsii.String("routingScope"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Tier: jsii.String("tier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html
//
type CfnRouterOutputMixinProps struct {
	// The Availability Zone of the router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-availabilityzone
	//
	AvailabilityZone *string `field:"optional" json:"availabilityZone" yaml:"availabilityZone"`
	// The configuration settings for a router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// The fabric configuration settings for the router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-fabricconfiguration
	//
	FabricConfiguration interface{} `field:"optional" json:"fabricConfiguration" yaml:"fabricConfiguration"`
	// The maintenance configuration settings applied to this router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-maintenanceconfiguration
	//
	MaintenanceConfiguration interface{} `field:"optional" json:"maintenanceConfiguration" yaml:"maintenanceConfiguration"`
	// The maximum bitrate for the router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-maximumbitrate
	//
	MaximumBitrate *float64 `field:"optional" json:"maximumBitrate" yaml:"maximumBitrate"`
	// The name of the router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The AWS Region where the router output is located.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-regionname
	//
	RegionName *string `field:"optional" json:"regionName" yaml:"regionName"`
	// Indicates whether the router output is configured for Regional or global routing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-routingscope
	//
	RoutingScope *string `field:"optional" json:"routingScope" yaml:"routingScope"`
	// Key-value pairs that can be used to tag and organize this router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The tier level of the router output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routeroutput.html#cfn-mediaconnect-routeroutput-tier
	//
	Tier *string `field:"optional" json:"tier" yaml:"tier"`
}

