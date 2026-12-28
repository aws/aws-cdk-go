package awscognito


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   acrLevelConfigProperty := &AcrLevelConfigProperty{
//   	AcrValue: jsii.String("acrValue"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrlevelconfig.html
//
type CfnUserPoolPropsMixin_AcrLevelConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrlevelconfig.html#cfn-cognito-userpool-acrlevelconfig-acrvalue
	//
	AcrValue *string `field:"optional" json:"acrValue" yaml:"acrValue"`
}

