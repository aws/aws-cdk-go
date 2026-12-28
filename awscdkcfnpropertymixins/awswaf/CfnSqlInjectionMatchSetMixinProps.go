package awswaf


// Properties for CfnSqlInjectionMatchSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_waf as waf } from '@aws-cdk/cfn-property-mixins';
//   const cfnSqlInjectionMatchSetMixinProps: waf.CfnSqlInjectionMatchSetMixinProps = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-sqlinjectionmatchset.html
//
type CfnSqlInjectionMatchSetMixinProps struct {
	// The name, if any, of the `SqlInjectionMatchSet` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-sqlinjectionmatchset.html#cfn-waf-sqlinjectionmatchset-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Specifies the parts of web requests that you want to inspect for snippets of malicious SQL code.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-waf-sqlinjectionmatchset.html#cfn-waf-sqlinjectionmatchset-sqlinjectionmatchtuples
	//
	SqlInjectionMatchTuples interface{} `field:"optional" json:"sqlInjectionMatchTuples" yaml:"sqlInjectionMatchTuples"`
}

