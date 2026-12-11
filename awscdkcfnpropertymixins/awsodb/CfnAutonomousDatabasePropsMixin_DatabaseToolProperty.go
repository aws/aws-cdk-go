package awsodb


// Information about a database tool.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseToolProperty := &DatabaseToolProperty{
//   	ComputeCount: jsii.Number(123),
//   	IsEnabled: jsii.Boolean(false),
//   	MaxIdleTimeInMinutes: jsii.Number(123),
//   	Name: jsii.String("name"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasetool.html
//
type CfnAutonomousDatabasePropsMixin_DatabaseToolProperty struct {
	// The compute count for the tool.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasetool.html#cfn-odb-autonomousdatabase-databasetool-computecount
	//
	ComputeCount *float64 `field:"optional" json:"computeCount" yaml:"computeCount"`
	// Indicates whether the tool is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasetool.html#cfn-odb-autonomousdatabase-databasetool-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// The maximum idle time, in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasetool.html#cfn-odb-autonomousdatabase-databasetool-maxidletimeinminutes
	//
	MaxIdleTimeInMinutes *float64 `field:"optional" json:"maxIdleTimeInMinutes" yaml:"maxIdleTimeInMinutes"`
	// The name of the database tool.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasetool.html#cfn-odb-autonomousdatabase-databasetool-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

