package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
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
type CfnFleetPropsMixin_MultiRegionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-multiregionconfiguration.html#cfn-deadline-fleet-multiregionconfiguration-regionselection
	//
	RegionSelection interface{} `field:"optional" json:"regionSelection" yaml:"regionSelection"`
}

