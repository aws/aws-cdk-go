package awsamplifygen3


// A preset gradual rollout strategy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   presetConfigProperty := &PresetConfigProperty{
//   	Preset: jsii.String("preset"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-presetconfig.html
//
type CfnEnvironmentPropsMixin_PresetConfigProperty struct {
	// The rollout preset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-presetconfig.html#cfn-amplifygen3-environment-presetconfig-preset
	//
	Preset *string `field:"optional" json:"preset" yaml:"preset"`
}

