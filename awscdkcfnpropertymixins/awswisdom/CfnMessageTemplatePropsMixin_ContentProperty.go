package awswisdom


// The content of the message template.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const contentProperty: wisdom.CfnMessageTemplatePropsMixin.ContentProperty = {
//     emailMessageTemplateContent: {
//       body: {
//         html: {
//           content: 'content',
//         },
//         plainText: {
//           content: 'content',
//         },
//       },
//       headers: [{
//         name: 'name',
//         value: 'value',
//       }],
//       subject: 'subject',
//     },
//     smsMessageTemplateContent: {
//       body: {
//         plainText: {
//           content: 'content',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-content.html
//
type CfnMessageTemplatePropsMixin_ContentProperty struct {
	// The content of the message template that applies to the email channel subtype.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-content.html#cfn-wisdom-messagetemplate-content-emailmessagetemplatecontent
	//
	EmailMessageTemplateContent interface{} `field:"optional" json:"emailMessageTemplateContent" yaml:"emailMessageTemplateContent"`
	// The content of message template that applies to SMS channel subtype.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-content.html#cfn-wisdom-messagetemplate-content-smsmessagetemplatecontent
	//
	SmsMessageTemplateContent interface{} `field:"optional" json:"smsMessageTemplateContent" yaml:"smsMessageTemplateContent"`
}

