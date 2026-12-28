package awswisdom


// The system attributes that are used with the message template.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const systemAttributesProperty: wisdom.CfnMessageTemplatePropsMixin.SystemAttributesProperty = {
//     customerEndpoint: {
//       address: 'address',
//     },
//     name: 'name',
//     systemEndpoint: {
//       address: 'address',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-systemattributes.html
//
type CfnMessageTemplatePropsMixin_SystemAttributesProperty struct {
	// The CustomerEndpoint attribute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-systemattributes.html#cfn-wisdom-messagetemplate-systemattributes-customerendpoint
	//
	CustomerEndpoint interface{} `field:"optional" json:"customerEndpoint" yaml:"customerEndpoint"`
	// The name of the task.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-systemattributes.html#cfn-wisdom-messagetemplate-systemattributes-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The SystemEndpoint attribute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-systemattributes.html#cfn-wisdom-messagetemplate-systemattributes-systemendpoint
	//
	SystemEndpoint interface{} `field:"optional" json:"systemEndpoint" yaml:"systemEndpoint"`
}

