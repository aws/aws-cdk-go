package awslambda


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   runtimeConfigProperty := &RuntimeConfigProperty{
//   	RuntimeAlias: jsii.String("runtimeAlias"),
//   	RuntimeArn: jsii.String("runtimeArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lambda-function-runtimeconfig.html
//
type CfnFunctionPropsMixin_RuntimeConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lambda-function-runtimeconfig.html#cfn-lambda-function-runtimeconfig-runtimealias
	//
	RuntimeAlias *string `field:"optional" json:"runtimeAlias" yaml:"runtimeAlias"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lambda-function-runtimeconfig.html#cfn-lambda-function-runtimeconfig-runtimearn
	//
	RuntimeArn *string `field:"optional" json:"runtimeArn" yaml:"runtimeArn"`
}

