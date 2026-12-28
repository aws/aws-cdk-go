package awswafv2


// The response body to use in a custom response to a web request.
//
// This is referenced by key from `CustomResponse` `CustomResponseBodyKey` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const customResponseBodyProperty: wafv2.CfnRuleGroupPropsMixin.CustomResponseBodyProperty = {
//     content: 'content',
//     contentType: 'contentType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-customresponsebody.html
//
type CfnRuleGroupPropsMixin_CustomResponseBodyProperty struct {
	// The payload of the custom response.
	//
	// You can use JSON escape strings in JSON content. To do this, you must specify JSON content in the `ContentType` setting.
	//
	// For information about the limits on count and size for custom request and response settings, see [AWS WAF quotas](https://docs.aws.amazon.com/waf/latest/developerguide/limits.html) in the *AWS WAF Developer Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-customresponsebody.html#cfn-wafv2-rulegroup-customresponsebody-content
	//
	Content *string `field:"optional" json:"content" yaml:"content"`
	// The type of content in the payload that you are defining in the `Content` string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-customresponsebody.html#cfn-wafv2-rulegroup-customresponsebody-contenttype
	//
	ContentType *string `field:"optional" json:"contentType" yaml:"contentType"`
}

