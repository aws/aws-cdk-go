package awsodb


// Summary information about the standby database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseStandbySummaryProperty := &DatabaseStandbySummaryProperty{
//   	LagTimeInSeconds: jsii.Number(123),
//   	Status: jsii.String("status"),
//   	StatusReason: jsii.String("statusReason"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasestandbysummary.html
//
type CfnAutonomousDatabasePropsMixin_DatabaseStandbySummaryProperty struct {
	// The lag time, in seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasestandbysummary.html#cfn-odb-autonomousdatabase-databasestandbysummary-lagtimeinseconds
	//
	LagTimeInSeconds *float64 `field:"optional" json:"lagTimeInSeconds" yaml:"lagTimeInSeconds"`
	// The current status of the standby database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasestandbysummary.html#cfn-odb-autonomousdatabase-databasestandbysummary-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// Additional information about the status.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasestandbysummary.html#cfn-odb-autonomousdatabase-databasestandbysummary-statusreason
	//
	StatusReason *string `field:"optional" json:"statusReason" yaml:"statusReason"`
}

