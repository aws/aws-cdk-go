package awsmediaconnect


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var immediate interface{}
//
//   fabricSwitchingConfigurationProperty := &FabricSwitchingConfigurationProperty{
//   	Immediate: immediate,
//   	KeyFrame: &KeyFrameFabricSwitchingConfigurationProperty{
//   		KeyFrameWaitMilliseconds: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricswitchingconfiguration.html
//
type CfnRouterOutputPropsMixin_FabricSwitchingConfigurationProperty struct {
	// The switching configuration where the router output switches to the new router input immediately.
	//
	// This type does not require any additional settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricswitchingconfiguration.html#cfn-mediaconnect-routeroutput-fabricswitchingconfiguration-immediate
	//
	Immediate interface{} `field:"optional" json:"immediate" yaml:"immediate"`
	// The switching configuration where the router output waits for a key frame on the new router input before it switches.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-fabricswitchingconfiguration.html#cfn-mediaconnect-routeroutput-fabricswitchingconfiguration-keyframe
	//
	KeyFrame interface{} `field:"optional" json:"keyFrame" yaml:"keyFrame"`
}

