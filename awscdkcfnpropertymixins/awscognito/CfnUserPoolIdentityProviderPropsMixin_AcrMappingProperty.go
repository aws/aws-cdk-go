package awscognito


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   acrMappingProperty := &AcrMappingProperty{
//   	Level1: jsii.String("level1"),
//   	Level2: jsii.String("level2"),
//   	Level3: jsii.String("level3"),
//   	Level4: jsii.String("level4"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpoolidentityprovider-acrmapping.html
//
type CfnUserPoolIdentityProviderPropsMixin_AcrMappingProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpoolidentityprovider-acrmapping.html#cfn-cognito-userpoolidentityprovider-acrmapping-level1
	//
	Level1 *string `field:"optional" json:"level1" yaml:"level1"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpoolidentityprovider-acrmapping.html#cfn-cognito-userpoolidentityprovider-acrmapping-level2
	//
	Level2 *string `field:"optional" json:"level2" yaml:"level2"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpoolidentityprovider-acrmapping.html#cfn-cognito-userpoolidentityprovider-acrmapping-level3
	//
	Level3 *string `field:"optional" json:"level3" yaml:"level3"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpoolidentityprovider-acrmapping.html#cfn-cognito-userpoolidentityprovider-acrmapping-level4
	//
	Level4 *string `field:"optional" json:"level4" yaml:"level4"`
}

