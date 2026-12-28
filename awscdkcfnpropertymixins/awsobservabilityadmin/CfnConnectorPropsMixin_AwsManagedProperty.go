package awsobservabilityadmin


// Flow logs in storage that AWS manages.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   awsManagedProperty := &AwsManagedProperty{
//   	RetentionDays: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-awsmanaged.html
//
type CfnConnectorPropsMixin_AwsManagedProperty struct {
	// How many days to keep the flow logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-awsmanaged.html#cfn-observabilityadmin-connector-awsmanaged-retentiondays
	//
	RetentionDays *float64 `field:"optional" json:"retentionDays" yaml:"retentionDays"`
}

