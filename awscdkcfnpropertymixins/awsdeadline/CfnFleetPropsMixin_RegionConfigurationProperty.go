package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   regionConfigurationProperty := &RegionConfigurationProperty{
//   	Region: jsii.String("region"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-regionconfiguration.html
//
type CfnFleetPropsMixin_RegionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-fleet-regionconfiguration.html#cfn-deadline-fleet-regionconfiguration-region
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
}

