package awscloudextensions


// The secret key, supplied inline or by reference to a Secrets Manager secret.
//
// Omit it to have the service generate one.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   secretKeyProperty := &SecretKeyProperty{
//   	Literal: jsii.String("literal"),
//   	Reference: jsii.String("reference"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-secretkey.html
//
type CfnProfileEntryPropsMixin_SecretKeyProperty struct {
	// The secret key value supplied inline.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-secretkey.html#cfn-cloudextensions-profileentry-secretkey-literal
	//
	Literal *string `field:"optional" json:"literal" yaml:"literal"`
	// The ARN of a Secrets Manager secret holding the secret key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-secretkey.html#cfn-cloudextensions-profileentry-secretkey-reference
	//
	Reference *string `field:"optional" json:"reference" yaml:"reference"`
}

