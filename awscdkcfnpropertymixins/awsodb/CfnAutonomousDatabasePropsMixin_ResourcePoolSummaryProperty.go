package awsodb


// Summary information about the elastic resource pool.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   resourcePoolSummaryProperty := &ResourcePoolSummaryProperty{
//   	IsDisabled: jsii.Boolean(false),
//   	PoolSize: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-resourcepoolsummary.html
//
type CfnAutonomousDatabasePropsMixin_ResourcePoolSummaryProperty struct {
	// Indicates whether the resource pool is disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-resourcepoolsummary.html#cfn-odb-autonomousdatabase-resourcepoolsummary-isdisabled
	//
	IsDisabled interface{} `field:"optional" json:"isDisabled" yaml:"isDisabled"`
	// The size of the resource pool.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-resourcepoolsummary.html#cfn-odb-autonomousdatabase-resourcepoolsummary-poolsize
	//
	PoolSize *float64 `field:"optional" json:"poolSize" yaml:"poolSize"`
}

