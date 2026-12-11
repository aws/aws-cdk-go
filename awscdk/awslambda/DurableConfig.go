package awslambda

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Configuration for durable functions.
//
// Lambda durable functions allow for long-running executions with persistent state.
//
// Example:
//   fn := lambda.NewFunction(this, jsii.String("MyFunction"), &FunctionProps{
//   	Runtime: lambda.Runtime_NODEJS_LATEST(),
//   	Handler: jsii.String("index.handler"),
//   	Code: lambda.Code_FromAsset(path.join(__dirname, jsii.String("lambda-handler"))),
//   	DurableConfig: &DurableConfig{
//   		ExecutionTimeout: awscdk.Duration_Hours(jsii.Number(1)),
//   		RetentionPeriod: awscdk.Duration_Days(jsii.Number(30)),
//   	},
//   })
//
type DurableConfig struct {
	// The amount of time that Lambda allows a durable function to run before stopping it.
	//
	// Must be between 1 and 31,622,400 seconds (366 days).
	ExecutionTimeout awscdk.Duration `field:"required" json:"executionTimeout" yaml:"executionTimeout"`
	// The AWS KMS customer managed key that encrypts durable execution data at rest.
	//
	// The key must be a symmetric encryption key in the function's Region. CDK requires the key itself,
	// not an alias. It is separate from `environmentEncryption`. CDK grants the execution role `kms:Decrypt`
	// through its IAM policy, and adds the Lambda service principal statement to the key policy when CDK can
	// edit it. Set `functionName` to a literal string to scope both to this function; without one, they match
	// every function in the account and Region.
	// See: https://docs.aws.amazon.com/lambda/latest/dg/durable-encryption.html
	//
	// Default: - Lambda encrypts durable execution data at rest by default.
	//
	KmsKey interfacesawskms.IKeyRef `field:"optional" json:"kmsKey" yaml:"kmsKey"`
	// The number of days after a durable execution is closed that Lambda retains its history.
	//
	// Must be between 1 and 90 days.
	//
	// The underlying configuration is expressed in whole numbers of days. Providing a Duration that
	// does not represent a whole number of days will result in a runtime or deployment error.
	// Default: Duration.days(14)
	//
	RetentionPeriod awscdk.Duration `field:"optional" json:"retentionPeriod" yaml:"retentionPeriod"`
}

