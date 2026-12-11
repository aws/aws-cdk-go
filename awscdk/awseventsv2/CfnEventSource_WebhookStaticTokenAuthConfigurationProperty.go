package awseventsv2


// The provider sends the secret as the value of an HTTP header.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   webhookStaticTokenAuthConfigurationProperty := &WebhookStaticTokenAuthConfigurationProperty{
//   	TokenHttpHeader: jsii.String("tokenHttpHeader"),
//
//   	// the properties below are optional
//   	SecretValue: jsii.String("secretValue"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookstatictokenauthconfiguration.html
//
type CfnEventSource_WebhookStaticTokenAuthConfigurationProperty struct {
	// The name of the header that carries the secret, for example X-Webhook-Secret.
	//
	// Must be a valid header name as defined in RFC 7230.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookstatictokenauthconfiguration.html#cfn-eventsv2-eventsource-webhookstatictokenauthconfiguration-tokenhttpheader
	//
	TokenHttpHeader *string `field:"required" json:"tokenHttpHeader" yaml:"tokenHttpHeader"`
	// The token the provider sends in the header.
	//
	// If you do not specify a token, Amazon EventBridge generates one. EventBridge stores the token only in AWS Secrets Manager and never returns it. Set on create only: changing this value in a template has no effect. To change the token, call RotateWebhookCredentials. The webhook URL does not change.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookstatictokenauthconfiguration.html#cfn-eventsv2-eventsource-webhookstatictokenauthconfiguration-secretvalue
	//
	SecretValue *string `field:"optional" json:"secretValue" yaml:"secretValue"`
}

