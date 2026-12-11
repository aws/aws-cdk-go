package awsamplifygen3


// How deployments roll out to the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gradualRolloutConfigProperty := &GradualRolloutConfigProperty{
//   	PresetConfig: &PresetConfigProperty{
//   		Preset: jsii.String("preset"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-gradualrolloutconfig.html
//
type CfnAppPropsMixin_GradualRolloutConfigProperty struct {
	// A preset gradual rollout strategy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-gradualrolloutconfig.html#cfn-amplifygen3-app-gradualrolloutconfig-presetconfig
	//
	PresetConfig interface{} `field:"optional" json:"presetConfig" yaml:"presetConfig"`
}

