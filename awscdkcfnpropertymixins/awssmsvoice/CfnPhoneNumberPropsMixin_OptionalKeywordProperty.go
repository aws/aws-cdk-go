package awssmsvoice


// The `OptionalKeyword` configuration.
//
// For more information, see [Keywords](https://docs.aws.amazon.com/sms-voice/latest/userguide/keywords.html) in the End User Messaging  User Guide.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_smsvoice as smsvoice } from '@aws-cdk/cfn-property-mixins';
//   const optionalKeywordProperty: smsvoice.CfnPhoneNumberPropsMixin.OptionalKeywordProperty = {
//     action: 'action',
//     keyword: 'keyword',
//     message: 'message',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-phonenumber-optionalkeyword.html
//
type CfnPhoneNumberPropsMixin_OptionalKeywordProperty struct {
	// The action to perform when the keyword is used.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-phonenumber-optionalkeyword.html#cfn-smsvoice-phonenumber-optionalkeyword-action
	//
	Action *string `field:"optional" json:"action" yaml:"action"`
	// The new keyword to add.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-phonenumber-optionalkeyword.html#cfn-smsvoice-phonenumber-optionalkeyword-keyword
	//
	Keyword *string `field:"optional" json:"keyword" yaml:"keyword"`
	// The message associated with the keyword.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-phonenumber-optionalkeyword.html#cfn-smsvoice-phonenumber-optionalkeyword-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
}

