package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   multiRegionConfigurationProperty := &MultiRegionConfigurationProperty{
//   	RegionSelection: &RegionSelectionConfigurationProperty{
//   		Regions: &[]interface{}{
//   			&RegionConfigurationProperty{
//   				Region: jsii.String("region"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-multiregionconfiguration.html
//
type CfnFleet_MultiRegionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-multiregionconfiguration.html#cfn-deadline-fleet-multiregionconfiguration-regionselection
	//
	RegionSelection interface{} `field:"required" json:"regionSelection" yaml:"regionSelection"`
}

