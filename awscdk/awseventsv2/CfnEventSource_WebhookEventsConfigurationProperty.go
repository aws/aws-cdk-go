package awseventsv2


// Receive events from an external provider, such as a SaaS application, that sends them as HTTPS POST requests to a webhook URL.
//
// The provider authenticates with an HTTP scheme instead of AWS credentials.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   webhookEventsConfigurationProperty := &WebhookEventsConfigurationProperty{
//   	AuthConfiguration: &WebhookAuthConfigurationProperty{
//   		BasicHttpAuthConfiguration: &WebhookBasicHttpAuthConfigurationProperty{
//   			Password: jsii.String("password"),
//   			Username: jsii.String("username"),
//   		},
//   		HmacAuthConfiguration: &WebhookHmacAuthConfigurationProperty{
//   			Algorithm: jsii.String("algorithm"),
//   			Encoding: jsii.String("encoding"),
//   			SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   			SignedMessageComposition: jsii.String("signedMessageComposition"),
//
//   			// the properties below are optional
//   			Delimiter: jsii.String("delimiter"),
//   			MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   			SecretEncoding: jsii.String("secretEncoding"),
//   			SecretValue: jsii.String("secretValue"),
//   			SignaturePrefix: jsii.String("signaturePrefix"),
//   			TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   			TimestampPrefix: jsii.String("timestampPrefix"),
//   			TimestampToleranceInSeconds: jsii.Number(123),
//   		},
//   		StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   			TokenHttpHeader: jsii.String("tokenHttpHeader"),
//
//   			// the properties below are optional
//   			SecretValue: jsii.String("secretValue"),
//   		},
//   	},
//   	RoleArn: jsii.String("roleArn"),
//
//   	// the properties below are optional
//   	DeduplicationConfiguration: &WebhookDeduplicationConfigurationProperty{
//   		DeduplicationType: jsii.String("deduplicationType"),
//   	},
//   	KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   	LogConfiguration: &LogConfigurationProperty{
//   		IncludePayload: jsii.String("includePayload"),
//   		Level: jsii.String("level"),
//   	},
//   	MetadataHttpHeaders: &[]*string{
//   		jsii.String("metadataHttpHeaders"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html
//
type CfnEventSource_WebhookEventsConfigurationProperty struct {
	// How the provider authenticates its webhook requests.
	//
	// Exactly one of the three variants must be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-authconfiguration
	//
	AuthConfiguration interface{} `field:"required" json:"authConfiguration" yaml:"authConfiguration"`
	// The ARN of the IAM role that Amazon EventBridge assumes to put the webhook's events on the event bus.
	//
	// The role must belong to the calling account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-rolearn
	//
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// Deduplication settings for a webhook event source's events.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-deduplicationconfiguration
	//
	DeduplicationConfiguration interface{} `field:"optional" json:"deduplicationConfiguration" yaml:"deduplicationConfiguration"`
	// The AWS KMS key that encrypts the event source's secret in AWS Secrets Manager.
	//
	// If you do not specify a key, the secret is encrypted with the AWS managed key aws/secretsmanager. A key you specify must be an enabled customer managed key in your account and Region. Changing the key re-encrypts the secret under the new key. The previous key can still decrypt the stored versions until the credential is next rotated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-kmskeyidentifier
	//
	KmsKeyIdentifier *string `field:"optional" json:"kmsKeyIdentifier" yaml:"kmsKeyIdentifier"`
	// Log settings for the webhook requests an event source receives.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-logconfiguration
	//
	LogConfiguration interface{} `field:"optional" json:"logConfiguration" yaml:"logConfiguration"`
	// The HTTP request headers to add to each event's metadata, up to 20.
	//
	// Header names are case-insensitive and cannot repeat. Amazon EventBridge adds each header under its lowercase name. If you do not specify headers, EventBridge adds none. You cannot list headers that carry credentials or describe the network path, or the header that carries the static token.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookeventsconfiguration.html#cfn-eventsv2-eventsource-webhookeventsconfiguration-metadatahttpheaders
	//
	MetadataHttpHeaders *[]*string `field:"optional" json:"metadataHttpHeaders" yaml:"metadataHttpHeaders"`
}

