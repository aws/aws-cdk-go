package awseventsv2


// The provider sends HTTP Basic authentication credentials: an Authorization header with the value "Basic " followed by the Base64 encoding of username:password.
//
// Specify both Username and Password, or omit both and Amazon EventBridge generates the pair. Specifying only one fails the request. EventBridge stores both only in AWS Secrets Manager and never returns them.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   webhookBasicHttpAuthConfigurationProperty := &WebhookBasicHttpAuthConfigurationProperty{
//   	Password: jsii.String("password"),
//   	Username: jsii.String("username"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookbasichttpauthconfiguration.html
//
type CfnEventSourcePropsMixin_WebhookBasicHttpAuthConfigurationProperty struct {
	// The password.
	//
	// Set on create only: changing this value in a template has no effect. To change the password, call RotateWebhookCredentials. The username and the webhook URL do not change.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookbasichttpauthconfiguration.html#cfn-eventsv2-eventsource-webhookbasichttpauthconfiguration-password
	//
	Password *string `field:"optional" json:"password" yaml:"password"`
	// The username.
	//
	// Cannot contain a colon or whitespace. Changing the username requires replacing the event source, which also requires a new Name and gives the event source a new webhook URL. RotateWebhookCredentials cannot change the username.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookbasichttpauthconfiguration.html#cfn-eventsv2-eventsource-webhookbasichttpauthconfiguration-username
	//
	Username *string `field:"optional" json:"username" yaml:"username"`
}

