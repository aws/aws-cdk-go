package awsmediaconnect


// The fabric configuration settings for the router output.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var immediate interface{}
//
//   fabricConfigurationProperty := &FabricConfigurationProperty{
//   	RecoveryLatencyMode: jsii.String("recoveryLatencyMode"),
//
//   	// the properties below are optional
//   	SwitchingConfiguration: &FabricSwitchingConfigurationProperty{
//   		Immediate: immediate,
//   		KeyFrame: &KeyFrameFabricSwitchingConfigurationProperty{
//   			KeyFrameWaitMilliseconds: jsii.Number(123),
//   		},
//   	},
//   	SwitchingMode: jsii.String("switchingMode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricconfiguration.html
//
type CfnRouterOutput_FabricConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricconfiguration.html#cfn-mediaconnect-routeroutput-fabricconfiguration-recoverylatencymode
	//
	RecoveryLatencyMode *string `field:"required" json:"recoveryLatencyMode" yaml:"recoveryLatencyMode"`
	// The configuration settings for switching between router inputs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricconfiguration.html#cfn-mediaconnect-routeroutput-fabricconfiguration-switchingconfiguration
	//
	SwitchingConfiguration interface{} `field:"optional" json:"switchingConfiguration" yaml:"switchingConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricconfiguration.html#cfn-mediaconnect-routeroutput-fabricconfiguration-switchingmode
	//
	SwitchingMode *string `field:"optional" json:"switchingMode" yaml:"switchingMode"`
}

