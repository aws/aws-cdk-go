package awswaf


// Properties for CfnByteMatchSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_waf as waf } from '@aws-cdk/cfn-property-mixins';
//   const cfnByteMatchSetMixinProps: waf.CfnByteMatchSetMixinProps = {
//     byteMatchTuples: [{
//       fieldToMatch: {
//         data: 'data',
//         type: 'type',
//       },
//       positionalConstraint: 'positionalConstraint',
//       targetString: 'targetString',
//       targetStringBase64: 'targetStringBase64',
//       textTransformation: 'textTransformation',
//     }],
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-bytematchset.html
//
type CfnByteMatchSetMixinProps struct {
	// Specifies the bytes (typically a string that corresponds with ASCII characters) that you want AWS WAF to search for in web requests, the location in requests that you want AWS WAF to search, and other settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-bytematchset.html#cfn-waf-bytematchset-bytematchtuples
	//
	ByteMatchTuples interface{} `field:"optional" json:"byteMatchTuples" yaml:"byteMatchTuples"`
	// The name of the `ByteMatchSet` .
	//
	// You can't change `Name` after you create a `ByteMatchSet` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-bytematchset.html#cfn-waf-bytematchset-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

