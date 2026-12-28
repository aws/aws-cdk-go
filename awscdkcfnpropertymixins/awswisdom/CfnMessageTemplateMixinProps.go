package awswisdom

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMessageTemplatePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const cfnMessageTemplateMixinProps: wisdom.CfnMessageTemplateMixinProps = {
//     channelSubtype: 'channelSubtype',
//     content: {
//       emailMessageTemplateContent: {
//         body: {
//           html: {
//             content: 'content',
//           },
//           plainText: {
//             content: 'content',
//           },
//         },
//         headers: [{
//           name: 'name',
//           value: 'value',
//         }],
//         subject: 'subject',
//       },
//       smsMessageTemplateContent: {
//         body: {
//           plainText: {
//             content: 'content',
//           },
//         },
//       },
//     },
//     defaultAttributes: {
//       agentAttributes: {
//         firstName: 'firstName',
//         lastName: 'lastName',
//       },
//       customAttributes: {
//         customAttributesKey: 'customAttributes',
//       },
//       customerProfileAttributes: {
//         accountNumber: 'accountNumber',
//         additionalInformation: 'additionalInformation',
//         address1: 'address1',
//         address2: 'address2',
//         address3: 'address3',
//         address4: 'address4',
//         billingAddress1: 'billingAddress1',
//         billingAddress2: 'billingAddress2',
//         billingAddress3: 'billingAddress3',
//         billingAddress4: 'billingAddress4',
//         billingCity: 'billingCity',
//         billingCountry: 'billingCountry',
//         billingCounty: 'billingCounty',
//         billingPostalCode: 'billingPostalCode',
//         billingProvince: 'billingProvince',
//         billingState: 'billingState',
//         birthDate: 'birthDate',
//         businessEmailAddress: 'businessEmailAddress',
//         businessName: 'businessName',
//         businessPhoneNumber: 'businessPhoneNumber',
//         city: 'city',
//         country: 'country',
//         county: 'county',
//         custom: {
//           customKey: 'custom',
//         },
//         emailAddress: 'emailAddress',
//         firstName: 'firstName',
//         gender: 'gender',
//         homePhoneNumber: 'homePhoneNumber',
//         lastName: 'lastName',
//         mailingAddress1: 'mailingAddress1',
//         mailingAddress2: 'mailingAddress2',
//         mailingAddress3: 'mailingAddress3',
//         mailingAddress4: 'mailingAddress4',
//         mailingCity: 'mailingCity',
//         mailingCountry: 'mailingCountry',
//         mailingCounty: 'mailingCounty',
//         mailingPostalCode: 'mailingPostalCode',
//         mailingProvince: 'mailingProvince',
//         mailingState: 'mailingState',
//         middleName: 'middleName',
//         mobilePhoneNumber: 'mobilePhoneNumber',
//         partyType: 'partyType',
//         phoneNumber: 'phoneNumber',
//         postalCode: 'postalCode',
//         profileArn: 'profileArn',
//         profileId: 'profileId',
//         province: 'province',
//         shippingAddress1: 'shippingAddress1',
//         shippingAddress2: 'shippingAddress2',
//         shippingAddress3: 'shippingAddress3',
//         shippingAddress4: 'shippingAddress4',
//         shippingCity: 'shippingCity',
//         shippingCountry: 'shippingCountry',
//         shippingCounty: 'shippingCounty',
//         shippingPostalCode: 'shippingPostalCode',
//         shippingProvince: 'shippingProvince',
//         shippingState: 'shippingState',
//         state: 'state',
//       },
//       systemAttributes: {
//         customerEndpoint: {
//           address: 'address',
//         },
//         name: 'name',
//         systemEndpoint: {
//           address: 'address',
//         },
//       },
//     },
//     description: 'description',
//     groupingConfiguration: {
//       criteria: 'criteria',
//       values: ['values'],
//     },
//     knowledgeBaseArn: 'knowledgeBaseArn',
//     language: 'language',
//     messageTemplateAttachments: [{
//       attachmentId: 'attachmentId',
//       attachmentName: 'attachmentName',
//       s3PresignedUrl: 's3PresignedUrl',
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html
//
type CfnMessageTemplateMixinProps struct {
	// The channel subtype this message template applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-channelsubtype
	//
	ChannelSubtype *string `field:"optional" json:"channelSubtype" yaml:"channelSubtype"`
	// The content of the message template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-content
	//
	Content interface{} `field:"optional" json:"content" yaml:"content"`
	// An object that specifies the default values to use for variables in the message template.
	//
	// This object contains different categories of key-value pairs. Each key defines a variable or placeholder in the message template. The corresponding value defines the default value for that variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-defaultattributes
	//
	DefaultAttributes interface{} `field:"optional" json:"defaultAttributes" yaml:"defaultAttributes"`
	// The description of the message template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The configuration information of the external data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-groupingconfiguration
	//
	GroupingConfiguration interface{} `field:"optional" json:"groupingConfiguration" yaml:"groupingConfiguration"`
	// The Amazon Resource Name (ARN) of the knowledge base.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-knowledgebasearn
	//
	KnowledgeBaseArn *string `field:"optional" json:"knowledgeBaseArn" yaml:"knowledgeBaseArn"`
	// The language code value for the language in which the quick response is written.
	//
	// The supported language codes include `de_DE` , `en_US` , `es_ES` , `fr_FR` , `id_ID` , `it_IT` , `ja_JP` , `ko_KR` , `pt_BR` , `zh_CN` , `zh_TW`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-language
	//
	Language *string `field:"optional" json:"language" yaml:"language"`
	// List of message template attachments.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-messagetemplateattachments
	//
	MessageTemplateAttachments interface{} `field:"optional" json:"messageTemplateAttachments" yaml:"messageTemplateAttachments"`
	// The name of the message template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The tags used to organize, track, or control access for this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html#cfn-wisdom-messagetemplate-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

