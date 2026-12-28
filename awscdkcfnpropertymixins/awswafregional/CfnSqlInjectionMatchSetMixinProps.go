package awswafregional


// Properties for CfnSqlInjectionMatchSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafregional as wafregional } from '@aws-cdk/cfn-property-mixins';
//   const cfnSqlInjectionMatchSetMixinProps: wafregional.CfnSqlInjectionMatchSetMixinProps = {
//     name: 'name',
//     sqlInjectionMatchTuples: [{
//       fieldToMatch: {
//         data: 'data',
//         type: 'type',
//       },
//       textTransformation: 'textTransformation',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sqlinjectionmatchset.html
//
type CfnSqlInjectionMatchSetMixinProps struct {
	// The name, if any, of the `SqlInjectionMatchSet` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sqlinjectionmatchset.html#cfn-wafregional-sqlinjectionmatchset-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Specifies the parts of web requests that you want to inspect for snippets of malicious SQL code.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sqlinjectionmatchset.html#cfn-wafregional-sqlinjectionmatchset-sqlinjectionmatchtuples
	//
	SqlInjectionMatchTuples interface{} `field:"optional" json:"sqlInjectionMatchTuples" yaml:"sqlInjectionMatchTuples"`
}

