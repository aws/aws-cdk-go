package awsmediaconnect


// The switching configuration where the router output waits for a key frame on the new router input before it switches.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   keyFrameFabricSwitchingConfigurationProperty := &KeyFrameFabricSwitchingConfigurationProperty{
//   	KeyFrameWaitMilliseconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-keyframefabricswitchingconfiguration.html
//
type CfnRouterOutputPropsMixin_KeyFrameFabricSwitchingConfigurationProperty struct {
	// The maximum time, in milliseconds, that the router output waits for a key frame on the new input before it switches.
	//
	// Set this value to at least the GOP (Group of Pictures) duration of your content, which your upstream encoder determines. If the wait time is shorter than the GOP duration, MediaConnect makes a best effort to switch without a key frame. The default is 3000.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mediaconnect-routeroutput-keyframefabricswitchingconfiguration.html#cfn-mediaconnect-routeroutput-keyframefabricswitchingconfiguration-keyframewaitmilliseconds
	//
	KeyFrameWaitMilliseconds *float64 `field:"optional" json:"keyFrameWaitMilliseconds" yaml:"keyFrameWaitMilliseconds"`
}

