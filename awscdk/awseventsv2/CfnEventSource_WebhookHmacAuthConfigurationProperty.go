package awseventsv2


// The provider signs each request with a hash-based message authentication code (HMAC) of the secret.
//
// Amazon EventBridge accepts the request if any signature in SignatureHttpHeader matches.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   webhookHmacAuthConfigurationProperty := &WebhookHmacAuthConfigurationProperty{
//   	Algorithm: jsii.String("algorithm"),
//   	Encoding: jsii.String("encoding"),
//   	SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   	SignedMessageComposition: jsii.String("signedMessageComposition"),
//
//   	// the properties below are optional
//   	Delimiter: jsii.String("delimiter"),
//   	MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   	SecretEncoding: jsii.String("secretEncoding"),
//   	SecretValue: jsii.String("secretValue"),
//   	SignaturePrefix: jsii.String("signaturePrefix"),
//   	TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   	TimestampPrefix: jsii.String("timestampPrefix"),
//   	TimestampToleranceInSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html
//
type CfnEventSource_WebhookHmacAuthConfigurationProperty struct {
	// The hash algorithm the provider uses to compute the signature.
	//
	// Valid values:
	// - SHA256 - SHA-256.
	// - SHA1 - SHA-1. Not recommended. Use SHA1 only for interoperability with a provider that cannot sign with SHA-256.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-algorithm
	//
	Algorithm *string `field:"required" json:"algorithm" yaml:"algorithm"`
	// How the provider encodes the signature in the header.
	//
	// Valid values:
	// - HEX - Hexadecimal.
	// - BASE64 - Base64.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-encoding
	//
	Encoding *string `field:"required" json:"encoding" yaml:"encoding"`
	// The name of the header that carries the signature, for example X-Hub-Signature-256.
	//
	// When TimestampHttpHeader names the same header, Delimiter, SignaturePrefix and TimestampPrefix are all required.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-signaturehttpheader
	//
	SignatureHttpHeader *string `field:"required" json:"signatureHttpHeader" yaml:"signatureHttpHeader"`
	// How the provider assembles the message it signs from the request.
	//
	// Valid values:
	// - BODY - The request body alone.
	// - TIMESTAMP_DOT_BODY - <timestamp>.<body>. Requires TimestampHttpHeader.
	// - MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY - <messageId>.<timestamp>.<body>, as in the Standard Webhooks specification. Requires TimestampHttpHeader and MessageIdHttpHeader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-signedmessagecomposition
	//
	SignedMessageComposition *string `field:"required" json:"signedMessageComposition" yaml:"signedMessageComposition"`
	// The separator between parts of the signature header value, for example a comma for a header value of t=1727816400,v1=<signature>, or a space when the header carries several signatures.
	//
	// Required when TimestampHttpHeader is the same header as SignatureHttpHeader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-delimiter
	//
	Delimiter *string `field:"optional" json:"delimiter" yaml:"delimiter"`
	// The name of the header that carries the message ID.
	//
	// Required when SignedMessageComposition is MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-messageidhttpheader
	//
	MessageIdHttpHeader *string `field:"optional" json:"messageIdHttpHeader" yaml:"messageIdHttpHeader"`
	// How the secret is encoded.
	//
	// RAW uses the secret's characters as the signing key. BASE64 decodes the secret first, as required by providers that issue Base64-encoded signing keys, such as those following the Standard Webhooks specification. If you do not specify an encoding, EventBridge uses RAW. Changing the encoding replaces the event source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-secretencoding
	//
	SecretEncoding *string `field:"optional" json:"secretEncoding" yaml:"secretEncoding"`
	// The signing key shared with the provider.
	//
	// If you do not specify a key, EventBridge generates one. EventBridge stores the key only in AWS Secrets Manager and never returns it. Set on create only: changing this value in a template has no effect. To change the key, call RotateWebhookCredentials. The webhook URL does not change.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-secretvalue
	//
	SecretValue *string `field:"optional" json:"secretValue" yaml:"secretValue"`
	// The text that precedes the signature in the header value, for example sha256=.
	//
	// Required when TimestampHttpHeader is the same header as SignatureHttpHeader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-signatureprefix
	//
	SignaturePrefix *string `field:"optional" json:"signaturePrefix" yaml:"signaturePrefix"`
	// The name of the header that carries the request timestamp.
	//
	// Required when SignedMessageComposition is TIMESTAMP_DOT_BODY or MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY, or when TimestampToleranceInSeconds is set. When it names the same header as SignatureHttpHeader, Delimiter, SignaturePrefix and TimestampPrefix are all required.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-timestamphttpheader
	//
	TimestampHttpHeader *string `field:"optional" json:"timestampHttpHeader" yaml:"timestampHttpHeader"`
	// The text that precedes the timestamp in the header value, for example t=.
	//
	// Required when TimestampHttpHeader is the same header as SignatureHttpHeader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-timestampprefix
	//
	TimestampPrefix *string `field:"optional" json:"timestampPrefix" yaml:"timestampPrefix"`
	// The maximum difference, in seconds, allowed between the request timestamp and the time EventBridge receives the request.
	//
	// Requests outside this window are rejected. If you do not specify a tolerance, EventBridge uses 300 seconds. Requires TimestampHttpHeader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookhmacauthconfiguration.html#cfn-eventsv2-eventsource-webhookhmacauthconfiguration-timestamptoleranceinseconds
	//
	TimestampToleranceInSeconds *float64 `field:"optional" json:"timestampToleranceInSeconds" yaml:"timestampToleranceInSeconds"`
}

