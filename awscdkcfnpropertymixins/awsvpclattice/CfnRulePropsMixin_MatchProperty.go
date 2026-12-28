package awsvpclattice


// Describes a rule match.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const matchProperty: vpclattice.CfnRulePropsMixin.MatchProperty = {
//     httpMatch: {
//       headerMatches: [{
//         caseSensitive: false,
//         match: {
//           contains: 'contains',
//           exact: 'exact',
//           prefix: 'prefix',
//         },
//         name: 'name',
//       }],
//       method: 'method',
//       pathMatch: {
//         caseSensitive: false,
//         match: {
//           exact: 'exact',
//           prefix: 'prefix',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-match.html
//
type CfnRulePropsMixin_MatchProperty struct {
	// The HTTP criteria that a rule must match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-match.html#cfn-vpclattice-rule-match-httpmatch
	//
	HttpMatch interface{} `field:"optional" json:"httpMatch" yaml:"httpMatch"`
}

