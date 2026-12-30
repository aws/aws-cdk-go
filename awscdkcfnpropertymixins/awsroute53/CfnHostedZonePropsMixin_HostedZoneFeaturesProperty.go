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
	// The Change Guardrail settings for the hosted zone.
	//
	// When a guardrail is enabled, Route 53 blocks the corresponding change. ``NS_OCCLUSION_CHECK`` is available on both the standard and advanced tiers; the other guardrails are available only on the advanced tier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-changeguardrails
	//
	ChangeGuardrails interface{} `field:"optional" json:"changeGuardrails" yaml:"changeGuardrails"`
	// The change history feature of a hosted zone.
	//
	// This complex type is read-only and reports whether change history is enabled and, when enabled, the earliest time the hosted zone's change history can be read from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-changehistory
	//
	ChangeHistory interface{} `field:"optional" json:"changeHistory" yaml:"changeHistory"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-enableacceleratedrecovery
	//
	EnableAcceleratedRecovery interface{} `field:"optional" json:"enableAcceleratedRecovery" yaml:"enableAcceleratedRecovery"`
	// Enables public DNS fallback for a private hosted zone.
	//
	// When a query for a name in the private hosted zone matches no existing name, Route 53 falls back to public DNS instead of returning a negative response. Fallback does not occur when the name exists but has no record of the requested type.
	//  Supported on private hosted zones only, and only when the hosted zone is on the advanced tier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzonefeatures.html#cfn-route53-hostedzone-hostedzonefeatures-enablepublicdnsfallback
	//
	EnablePublicDnsFallback interface{} `field:"optional" json:"enablePublicDnsFallback" yaml:"enablePublicDnsFallback"`
}

