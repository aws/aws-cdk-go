package awswafv2


// A rule statement used to search web request components for a match against a single regular expression.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const all: any;
//   declare const allQueryArguments: any;
//   declare const method: any;
//   declare const queryString: any;
//   declare const singleHeader: any;
//   declare const singleQueryArgument: any;
//   declare const uriPath: any;
//   const regexMatchStatementProperty: wafv2.CfnRuleGroupPropsMixin.RegexMatchStatementProperty = {
//     fieldToMatch: {
//       allQueryArguments: allQueryArguments,
//       body: {
//         oversizeHandling: 'oversizeHandling',
//       },
//       cookies: {
//         matchPattern: {
//           all: all,
//           excludedCookies: ['excludedCookies'],
//           includedCookies: ['includedCookies'],
//         },
//         matchScope: 'matchScope',
//         oversizeHandling: 'oversizeHandling',
//       },
//       headerOrder: {
//         oversizeHandling: 'oversizeHandling',
//       },
//       headers: {
//         matchPattern: {
//           all: all,
//           excludedHeaders: ['excludedHeaders'],
//           includedHeaders: ['includedHeaders'],
//         },
//         matchScope: 'matchScope',
//         oversizeHandling: 'oversizeHandling',
//       },
//       ja3Fingerprint: {
//         fallbackBehavior: 'fallbackBehavior',
//       },
//       ja4Fingerprint: {
//         fallbackBehavior: 'fallbackBehavior',
//       },
//       jsonBody: {
//         invalidFallbackBehavior: 'invalidFallbackBehavior',
//         matchPattern: {
//           all: all,
//           includedPaths: ['includedPaths'],
//         },
//         matchScope: 'matchScope',
//         oversizeHandling: 'oversizeHandling',
//       },
//       method: method,
//       queryString: queryString,
//       singleHeader: singleHeader,
//       singleQueryArgument: singleQueryArgument,
//       uriFragment: {
//         fallbackBehavior: 'fallbackBehavior',
//       },
//       uriPath: uriPath,
//     },
//     preParseTextTransformations: [{
//       priority: 123,
//       type: 'type',
//     }],
//     regexString: 'regexString',
//     textTransformations: [{
//       priority: 123,
//       type: 'type',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-regexmatchstatement.html
//
type CfnRuleGroupPropsMixin_RegexMatchStatementProperty struct {
	// The part of the web request that you want AWS WAF to inspect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-regexmatchstatement.html#cfn-wafv2-rulegroup-regexmatchstatement-fieldtomatch
	//
	FieldToMatch interface{} `field:"optional" json:"fieldToMatch" yaml:"fieldToMatch"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-regexmatchstatement.html#cfn-wafv2-rulegroup-regexmatchstatement-preparsetexttransformations
	//
	PreParseTextTransformations interface{} `field:"optional" json:"preParseTextTransformations" yaml:"preParseTextTransformations"`
	// The string representing the regular expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-regexmatchstatement.html#cfn-wafv2-rulegroup-regexmatchstatement-regexstring
	//
	RegexString *string `field:"optional" json:"regexString" yaml:"regexString"`
	// Text transformations eliminate some of the unusual formatting that attackers use in web requests in an effort to bypass detection.
	//
	// If you specify one or more transformations in a rule statement, AWS WAF performs all transformations on the content of the request component identified by `FieldToMatch` , starting from the lowest priority setting, before inspecting the content for a match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-regexmatchstatement.html#cfn-wafv2-rulegroup-regexmatchstatement-texttransformations
	//
	TextTransformations interface{} `field:"optional" json:"textTransformations" yaml:"textTransformations"`
}

