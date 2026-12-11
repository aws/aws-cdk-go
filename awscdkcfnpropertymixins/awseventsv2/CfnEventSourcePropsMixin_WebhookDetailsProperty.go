package awseventsv2


// Values Amazon EventBridge generated for a webhook event source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   webhookDetailsProperty := &WebhookDetailsProperty{
//   	SecretArn: jsii.String("secretArn"),
//   	WebhookUrl: jsii.String("webhookUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookdetails.html
//
type CfnEventSourcePropsMixin_WebhookDetailsProperty struct {
	// The ARN of the AWS Secrets Manager secret, in your account, that holds the webhook credential.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookdetails.html#cfn-eventsv2-eventsource-webhookdetails-secretarn
	//
	SecretArn *string `field:"optional" json:"secretArn" yaml:"secretArn"`
	// The HTTPS URL to configure at the event provider.
	//
	// The URL does not change for the life of the event source. Treat the URL as a credential. The URL appears in stack describe output and in drift detection results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookdetails.html#cfn-eventsv2-eventsource-webhookdetails-webhookurl
	//
	WebhookUrl *string `field:"optional" json:"webhookUrl" yaml:"webhookUrl"`
}

