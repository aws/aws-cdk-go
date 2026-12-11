package awseventsv2


// How the provider authenticates its webhook requests.
//
// Exactly one of the three variants must be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   webhookAuthConfigurationProperty := &WebhookAuthConfigurationProperty{
//   	BasicHttpAuthConfiguration: &WebhookBasicHttpAuthConfigurationProperty{
//   		Password: jsii.String("password"),
//   		Username: jsii.String("username"),
//   	},
//   	HmacAuthConfiguration: &WebhookHmacAuthConfigurationProperty{
//   		Algorithm: jsii.String("algorithm"),
//   		Encoding: jsii.String("encoding"),
//   		SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   		SignedMessageComposition: jsii.String("signedMessageComposition"),
//
//   		// the properties below are optional
//   		Delimiter: jsii.String("delimiter"),
//   		MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   		SecretEncoding: jsii.String("secretEncoding"),
//   		SecretValue: jsii.String("secretValue"),
//   		SignaturePrefix: jsii.String("signaturePrefix"),
//   		TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   		TimestampPrefix: jsii.String("timestampPrefix"),
//   		TimestampToleranceInSeconds: jsii.Number(123),
//   	},
//   	StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   		TokenHttpHeader: jsii.String("tokenHttpHeader"),
//
//   		// the properties below are optional
//   		SecretValue: jsii.String("secretValue"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookauthconfiguration.html
//
type CfnEventSource_WebhookAuthConfigurationProperty struct {
	// The provider sends HTTP Basic authentication credentials: an Authorization header with the value "Basic " followed by the Base64 encoding of username:password.
	//
	// Specify both Username and Password, or omit both and Amazon EventBridge generates the pair. Specifying only one fails the request. EventBridge stores both only in AWS Secrets Manager and never returns them.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookauthconfiguration.html#cfn-eventsv2-eventsource-webhookauthconfiguration-basichttpauthconfiguration
	//
	BasicHttpAuthConfiguration interface{} `field:"optional" json:"basicHttpAuthConfiguration" yaml:"basicHttpAuthConfiguration"`
	// The provider signs each request with a hash-based message authentication code (HMAC) of the secret.
	//
	// Amazon EventBridge accepts the request if any signature in SignatureHttpHeader matches.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookauthconfiguration.html#cfn-eventsv2-eventsource-webhookauthconfiguration-hmacauthconfiguration
	//
	HmacAuthConfiguration interface{} `field:"optional" json:"hmacAuthConfiguration" yaml:"hmacAuthConfiguration"`
	// The provider sends the secret as the value of an HTTP header.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookauthconfiguration.html#cfn-eventsv2-eventsource-webhookauthconfiguration-statictokenauthconfiguration
	//
	StaticTokenAuthConfiguration interface{} `field:"optional" json:"staticTokenAuthConfiguration" yaml:"staticTokenAuthConfiguration"`
}

