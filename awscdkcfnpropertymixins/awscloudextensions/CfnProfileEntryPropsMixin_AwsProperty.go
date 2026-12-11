package awscloudextensions


// Permission to call AWS service APIs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   awsProperty := &AwsProperty{
//   	Services: map[string][]*string{
//   		"servicesKey": []*string{
//   			jsii.String("services"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-aws.html
//
type CfnProfileEntryPropsMixin_AwsProperty struct {
	// A map of AWS service names to the list of API operations the extension is allowed to invoke.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-aws.html#cfn-cloudextensions-profileentry-aws-services
	//
	Services interface{} `field:"optional" json:"services" yaml:"services"`
}

