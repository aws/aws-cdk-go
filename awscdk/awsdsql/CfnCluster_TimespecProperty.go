package awsdsql


// An instant as seconds and nanoseconds since 1970-01-01T00:00:00Z.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   timespecProperty := &TimespecProperty{
//   	Seconds: jsii.Number(123),
//
//   	// the properties below are optional
//   	Nanoseconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-timespec.html
//
type CfnCluster_TimespecProperty struct {
	// Whole seconds since 1970-01-01T00:00:00Z.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-timespec.html#cfn-dsql-cluster-timespec-seconds
	//
	Seconds *float64 `field:"required" json:"seconds" yaml:"seconds"`
	// Nanoseconds added to Seconds, from 0 to 999999999.
	//
	// Defaults to 0.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-timespec.html#cfn-dsql-cluster-timespec-nanoseconds
	//
	Nanoseconds *float64 `field:"optional" json:"nanoseconds" yaml:"nanoseconds"`
}

