package awseventsv2


// Event source configuration.
//
// Exactly one of the three variants must be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   eventSourceConfigurationProperty := &EventSourceConfigurationProperty{
//   	AwsServiceEventsConfiguration: &AwsServiceEventsConfigurationProperty{
//   		AwsService: jsii.String("awsService"),
//   		OnFailureConfiguration: &OnFailureConfigurationProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		Pattern: jsii.String("pattern"),
//   	},
//   	PartnerEventsConfiguration: &PartnerEventsConfigurationProperty{
//   		OnFailureConfiguration: &OnFailureConfigurationProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		PartnerBusKmsKeyIdentifier: jsii.String("partnerBusKmsKeyIdentifier"),
//   		PartnerEventSourceArn: jsii.String("partnerEventSourceArn"),
//   		Pattern: jsii.String("pattern"),
//   	},
//   	WebhookEventsConfiguration: &WebhookEventsConfigurationProperty{
//   		AuthConfiguration: &WebhookAuthConfigurationProperty{
//   			BasicHttpAuthConfiguration: &WebhookBasicHttpAuthConfigurationProperty{
//   				Password: jsii.String("password"),
//   				Username: jsii.String("username"),
//   			},
//   			HmacAuthConfiguration: &WebhookHmacAuthConfigurationProperty{
//   				Algorithm: jsii.String("algorithm"),
//   				Delimiter: jsii.String("delimiter"),
//   				Encoding: jsii.String("encoding"),
//   				MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   				SecretEncoding: jsii.String("secretEncoding"),
//   				SecretValue: jsii.String("secretValue"),
//   				SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   				SignaturePrefix: jsii.String("signaturePrefix"),
//   				SignedMessageComposition: jsii.String("signedMessageComposition"),
//   				TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   				TimestampPrefix: jsii.String("timestampPrefix"),
//   				TimestampToleranceInSeconds: jsii.Number(123),
//   			},
//   			StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   				SecretValue: jsii.String("secretValue"),
//   				TokenHttpHeader: jsii.String("tokenHttpHeader"),
//   			},
//   		},
//   		DeduplicationConfiguration: &WebhookDeduplicationConfigurationProperty{
//   			DeduplicationType: jsii.String("deduplicationType"),
//   		},
//   		KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   		LogConfiguration: &LogConfigurationProperty{
//   			IncludePayload: jsii.String("includePayload"),
//   			Level: jsii.String("level"),
//   		},
//   		MetadataHttpHeaders: &[]*string{
//   			jsii.String("metadataHttpHeaders"),
//   		},
//   		RoleArn: jsii.String("roleArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourceconfiguration.html
//
type CfnEventSourcePropsMixin_EventSourceConfigurationProperty struct {
	// Forward a single AWS service's events from the account's default event bus.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourceconfiguration.html#cfn-eventsv2-eventsource-eventsourceconfiguration-awsserviceeventsconfiguration
	//
	AwsServiceEventsConfiguration interface{} `field:"optional" json:"awsServiceEventsConfiguration" yaml:"awsServiceEventsConfiguration"`
	// Forward a partner event source's events through a managed partner event bus.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourceconfiguration.html#cfn-eventsv2-eventsource-eventsourceconfiguration-partnereventsconfiguration
	//
	PartnerEventsConfiguration interface{} `field:"optional" json:"partnerEventsConfiguration" yaml:"partnerEventsConfiguration"`
	// Receive events from an external provider, such as a SaaS application, that sends them as HTTPS POST requests to a webhook URL.
	//
	// The provider authenticates with an HTTP scheme instead of AWS credentials.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourceconfiguration.html#cfn-eventsv2-eventsource-eventsourceconfiguration-webhookeventsconfiguration
	//
	WebhookEventsConfiguration interface{} `field:"optional" json:"webhookEventsConfiguration" yaml:"webhookEventsConfiguration"`
}

