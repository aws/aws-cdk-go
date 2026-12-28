package awsvpclattice


// Describes criteria that can be applied to incoming requests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const httpMatchProperty: vpclattice.CfnRulePropsMixin.HttpMatchProperty = {
//     headerMatches: [{
//       caseSensitive: false,
//       match: {
//         contains: 'contains',
//         exact: 'exact',
//         prefix: 'prefix',
//       },
//       name: 'name',
//     }],
//     method: 'method',
//     pathMatch: {
//       caseSensitive: false,
//       match: {
//         exact: 'exact',
//         prefix: 'prefix',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-httpmatch.html
//
type CfnRulePropsMixin_HttpMatchProperty struct {
	// The header matches.
	//
	// Matches incoming requests with rule based on request header value before applying rule action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-httpmatch.html#cfn-vpclattice-rule-httpmatch-headermatches
	//
	HeaderMatches interface{} `field:"optional" json:"headerMatches" yaml:"headerMatches"`
	// The HTTP method type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-httpmatch.html#cfn-vpclattice-rule-httpmatch-method
	//
	Method *string `field:"optional" json:"method" yaml:"method"`
	// The path match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-httpmatch.html#cfn-vpclattice-rule-httpmatch-pathmatch
	//
	PathMatch interface{} `field:"optional" json:"pathMatch" yaml:"pathMatch"`
}

