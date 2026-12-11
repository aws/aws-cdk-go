package awsodb


// The scheduling details for a scheduled start or stop of the Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   scheduledOperationDetailsProperty := &ScheduledOperationDetailsProperty{
//   	DayOfWeek: jsii.String("dayOfWeek"),
//
//   	// the properties below are optional
//   	ScheduledStartTime: jsii.String("scheduledStartTime"),
//   	ScheduledStopTime: jsii.String("scheduledStopTime"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-scheduledoperationdetails.html
//
type CfnAutonomousDatabase_ScheduledOperationDetailsProperty struct {
	// The day of the week for the scheduled operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-scheduledoperationdetails.html#cfn-odb-autonomousdatabase-scheduledoperationdetails-dayofweek
	//
	DayOfWeek *string `field:"required" json:"dayOfWeek" yaml:"dayOfWeek"`
	// The scheduled start time, in hh:mm format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-scheduledoperationdetails.html#cfn-odb-autonomousdatabase-scheduledoperationdetails-scheduledstarttime
	//
	ScheduledStartTime *string `field:"optional" json:"scheduledStartTime" yaml:"scheduledStartTime"`
	// The scheduled stop time, in hh:mm format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-scheduledoperationdetails.html#cfn-odb-autonomousdatabase-scheduledoperationdetails-scheduledstoptime
	//
	ScheduledStopTime *string `field:"optional" json:"scheduledStopTime" yaml:"scheduledStopTime"`
}

