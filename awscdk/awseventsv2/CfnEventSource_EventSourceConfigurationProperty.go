package awseventsv2


// Event source configuration.
//
// Exactly one of the three variants must be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   eventSourceConfigurationProperty := &EventSourceConfigurationProperty{
//   	AwsServiceEventsConfiguration: &AwsServiceEventsConfigurationProperty{
//   		AwsService: jsii.String("awsService"),
//
//   		// the properties below are optional
//   		OnFailureConfiguration: &OnFailureConfigurationProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		Pattern: jsii.String("pattern"),
//   	},
//   	PartnerEventsConfiguration: &PartnerEventsConfigurationProperty{
//   		PartnerEventSourceArn: jsii.String("partnerEventSourceArn"),
//
//   		// the properties below are optional
//   		OnFailureConfiguration: &OnFailureConfigurationProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		PartnerBusKmsKeyIdentifier: jsii.String("partnerBusKmsKeyIdentifier"),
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
//   				Encoding: jsii.String("encoding"),
//   				SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   				SignedMessageComposition: jsii.String("signedMessageComposition"),
//
//   				// the properties below are optional
//   				Delimiter: jsii.String("delimiter"),
//   				MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   				SecretEncoding: jsii.String("secretEncoding"),
//   				SecretValue: jsii.String("secretValue"),
//   				SignaturePrefix: jsii.String("signaturePrefix"),
//   				TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   				TimestampPrefix: jsii.String("timestampPrefix"),
//   				TimestampToleranceInSeconds: jsii.Number(123),
//   			},
//   			StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   				TokenHttpHeader: jsii.String("tokenHttpHeader"),
//
//   				// the properties below are optional
//   				SecretValue: jsii.String("secretValue"),
//   			},
//   		},
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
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
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourceconfiguration.html
//
type CfnEventSource_EventSourceConfigurationProperty struct {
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

