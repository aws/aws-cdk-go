package awsdlm


// **[Multi-Availability Zone policies only]** Cross-Region copy configuration.
//
// Both `CopyInterval` and `Destinations` are required when set. Specify `{}` to disable cross-Region copying; omit to keep the current setting.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   crossRegionCopyConfigurationProperty := &CrossRegionCopyConfigurationProperty{
//   	CopyInterval: &CopyIntervalProperty{
//   		Interval: jsii.Number(123),
//   		IntervalUnit: jsii.String("intervalUnit"),
//   	},
//   	Destinations: &[]interface{}{
//   		&CrossRegionCopyTargetProperty{
//   			TargetRegion: jsii.String("targetRegion"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-crossregioncopyconfiguration.html
//
type CfnLifecyclePolicyPropsMixin_CrossRegionCopyConfigurationProperty struct {
	// **[Multi-Availability Zone policies only]** Specifies how often the policy copies snapshots to the destination Regions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-crossregioncopyconfiguration.html#cfn-dlm-lifecyclepolicy-crossregioncopyconfiguration-copyinterval
	//
	CopyInterval interface{} `field:"optional" json:"copyInterval" yaml:"copyInterval"`
	// The destination Regions for the snapshot copies.
	//
	// You can specify up to 3 destination Regions. Each Region can be specified only once.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-crossregioncopyconfiguration.html#cfn-dlm-lifecyclepolicy-crossregioncopyconfiguration-destinations
	//
	Destinations interface{} `field:"optional" json:"destinations" yaml:"destinations"`
}

