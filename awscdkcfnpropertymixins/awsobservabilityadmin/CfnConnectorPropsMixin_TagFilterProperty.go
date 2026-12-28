package awsobservabilityadmin


// Matches Azure resources that have a tag key with one of the values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   tagFilterProperty := &TagFilterProperty{
//   	Key: jsii.String("key"),
//   	Values: &[]*string{
//   		jsii.String("values"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-tagfilter.html
//
type CfnConnectorPropsMixin_TagFilterProperty struct {
	// The tag key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-tagfilter.html#cfn-observabilityadmin-connector-tagfilter-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The tag values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-tagfilter.html#cfn-observabilityadmin-connector-tagfilter-values
	//
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

