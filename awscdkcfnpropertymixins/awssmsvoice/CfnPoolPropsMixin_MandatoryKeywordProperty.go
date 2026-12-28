package awssmsvoice


// The keywords `HELP` and `STOP` are mandatory keywords that each phone number must have.
//
// For more information, see [Keywords](https://docs.aws.amazon.com/sms-voice/latest/userguide/keywords.html) in the End User Messaging  User Guide.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_smsvoice as smsvoice } from '@aws-cdk/cfn-property-mixins';
//   const mandatoryKeywordProperty: smsvoice.CfnPoolPropsMixin.MandatoryKeywordProperty = {
//     message: 'message',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-pool-mandatorykeyword.html
//
type CfnPoolPropsMixin_MandatoryKeywordProperty struct {
	// The message associated with the keyword.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-smsvoice-pool-mandatorykeyword.html#cfn-smsvoice-pool-mandatorykeyword-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
}

