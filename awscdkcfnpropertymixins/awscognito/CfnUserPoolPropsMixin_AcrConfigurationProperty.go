package awscognito


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   acrConfigurationProperty := &AcrConfigurationProperty{
//   	Level1: &AcrLevelConfigProperty{
//   		AcrValue: jsii.String("acrValue"),
//   	},
//   	Level2: &AcrLevelConfigProperty{
//   		AcrValue: jsii.String("acrValue"),
//   	},
//   	Level3: &AcrLevelConfigProperty{
//   		AcrValue: jsii.String("acrValue"),
//   	},
//   	Level4: &AcrLevelConfigProperty{
//   		AcrValue: jsii.String("acrValue"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrconfiguration.html
//
type CfnUserPoolPropsMixin_AcrConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrconfiguration.html#cfn-cognito-userpool-acrconfiguration-level1
	//
	Level1 interface{} `field:"optional" json:"level1" yaml:"level1"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrconfiguration.html#cfn-cognito-userpool-acrconfiguration-level2
	//
	Level2 interface{} `field:"optional" json:"level2" yaml:"level2"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrconfiguration.html#cfn-cognito-userpool-acrconfiguration-level3
	//
	Level3 interface{} `field:"optional" json:"level3" yaml:"level3"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-acrconfiguration.html#cfn-cognito-userpool-acrconfiguration-level4
	//
	Level4 interface{} `field:"optional" json:"level4" yaml:"level4"`
}

