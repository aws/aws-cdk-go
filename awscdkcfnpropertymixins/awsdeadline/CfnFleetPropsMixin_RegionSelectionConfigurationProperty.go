package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   regionSelectionConfigurationProperty := &RegionSelectionConfigurationProperty{
//   	Regions: &[]interface{}{
//   		&RegionConfigurationProperty{
//   			Region: jsii.String("region"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-regionselectionconfiguration.html
//
type CfnFleetPropsMixin_RegionSelectionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-regionselectionconfiguration.html#cfn-deadline-fleet-regionselectionconfiguration-regions
	//
	Regions interface{} `field:"optional" json:"regions" yaml:"regions"`
}

