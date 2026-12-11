package awsroute53


// Represents the features configuration for a hosted zone, including the status of various features and any associated failure reasons.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   hostedZoneFeaturesProperty := &HostedZoneFeaturesProperty{
//   	ChangeGuardrails: &[]interface{}{
//   		&ChangeGuardrailProperty{
//   			Name: jsii.String("name"),
//   			Status: jsii.String("status"),
//   		},
//   	},
//   	ChangeHistory: &ChangeHistoryProperty{
//   		RetentionStartsAt: jsii.String("retentionStartsAt"),
//   		Status: jsii.String("status"),
//   	},
//   	EnableAcceleratedRecovery: jsii.Boolean(false),
//   	EnablePublicDnsFallback: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html
//
type CfnHostedZonePropsMixin_HostedZoneFeaturesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-changeguardrails
	//
	ChangeGuardrails interface{} `field:"optional" json:"changeGuardrails" yaml:"changeGuardrails"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-changehistory
	//
	ChangeHistory interface{} `field:"optional" json:"changeHistory" yaml:"changeHistory"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-enableacceleratedrecovery
	//
	EnableAcceleratedRecovery interface{} `field:"optional" json:"enableAcceleratedRecovery" yaml:"enableAcceleratedRecovery"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-enablepublicdnsfallback
	//
	EnablePublicDnsFallback interface{} `field:"optional" json:"enablePublicDnsFallback" yaml:"enablePublicDnsFallback"`
}

