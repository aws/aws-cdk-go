package awswafv2


// A logical rule statement used to combine other rule statements with AND logic.
//
// You provide more than one `Statement` within the `AndStatement` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const all: any;
//   declare const allQueryArguments: any;
//   declare const andStatementProperty_: wafv2.CfnRuleGroupPropsMixin.AndStatementProperty;
//   declare const asn: any;
//   declare const forwardedIp: any;
//   declare const httpMethod: any;
//   declare const ip: any;
//   declare const method: any;
//   declare const queryString: any;
//   declare const singleHeader: any;
//   declare const singleQueryArgument: any;
//   declare const statementProperty_: wafv2.CfnRuleGroupPropsMixin.StatementProperty;
//   declare const uriPath: any;
//   const andStatementProperty: wafv2.CfnRuleGroupPropsMixin.AndStatementProperty = {
//     statements: [{
//       andStatement: andStatementProperty_,
//       asnMatchStatement: {
//         asnList: [123],
//         forwardedIpConfig: {
//           fallbackBehavior: 'fallbackBehavior',
//           headerName: 'headerName',
//         },
//       },
//       byteMatchStatement: {
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         positionalConstraint: 'positionalConstraint',
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         searchString: 'searchString',
//         searchStringBase64: 'searchStringBase64',
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//       geoMatchStatement: {
//         countryCodes: ['countryCodes'],
//         forwardedIpConfig: {
//           fallbackBehavior: 'fallbackBehavior',
//           headerName: 'headerName',
//         },
//       },
//       ipSetReferenceStatement: {
//         arn: 'arn',
//         ipSetForwardedIpConfig: {
//           fallbackBehavior: 'fallbackBehavior',
//           headerName: 'headerName',
//           position: 'position',
//         },
//       },
//       labelMatchStatement: {
//         key: 'key',
//         scope: 'scope',
//       },
//       notStatement: {
//         statement: statementProperty_,
//       },
//       orStatement: {
//         statements: [statementProperty_],
//       },
//       rateBasedStatement: {
//         aggregateKeyType: 'aggregateKeyType',
//         customKeys: [{
//           asn: asn,
//           cookie: {
//             name: 'name',
//             textTransformations: [{
//               priority: 123,
//               type: 'type',
//             }],
//           },
//           forwardedIp: forwardedIp,
//           header: {
//             name: 'name',
//             textTransformations: [{
//               priority: 123,
//               type: 'type',
//             }],
//           },
//           httpMethod: httpMethod,
//           ip: ip,
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           labelNamespace: {
//             namespace: 'namespace',
//           },
//           queryArgument: {
//             name: 'name',
//             textTransformations: [{
//               priority: 123,
//               type: 'type',
//             }],
//           },
//           queryString: {
//             textTransformations: [{
//               priority: 123,
//               type: 'type',
//             }],
//           },
//           uriPath: {
//             textTransformations: [{
//               priority: 123,
//               type: 'type',
//             }],
//           },
//         }],
//         evaluationWindowSec: 123,
//         forwardedIpConfig: {
//           fallbackBehavior: 'fallbackBehavior',
//           headerName: 'headerName',
//         },
//         limit: 123,
//         scopeDownStatement: statementProperty_,
//       },
//       regexMatchStatement: {
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         regexString: 'regexString',
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//       regexPatternSetReferenceStatement: {
//         arn: 'arn',
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//       sizeConstraintStatement: {
//         comparisonOperator: 'comparisonOperator',
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         size: 123,
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//       sqliMatchStatement: {
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         sensitivityLevel: 'sensitivityLevel',
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//       xssMatchStatement: {
//         fieldToMatch: {
//           allQueryArguments: allQueryArguments,
//           body: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           cookies: {
//             matchPattern: {
//               all: all,
//               excludedCookies: ['excludedCookies'],
//               includedCookies: ['includedCookies'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           headerOrder: {
//             oversizeHandling: 'oversizeHandling',
//           },
//           headers: {
//             matchPattern: {
//               all: all,
//               excludedHeaders: ['excludedHeaders'],
//               includedHeaders: ['includedHeaders'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           ja3Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           ja4Fingerprint: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           jsonBody: {
//             invalidFallbackBehavior: 'invalidFallbackBehavior',
//             matchPattern: {
//               all: all,
//               includedPaths: ['includedPaths'],
//             },
//             matchScope: 'matchScope',
//             oversizeHandling: 'oversizeHandling',
//           },
//           method: method,
//           queryString: queryString,
//           singleHeader: singleHeader,
//           singleQueryArgument: singleQueryArgument,
//           uriFragment: {
//             fallbackBehavior: 'fallbackBehavior',
//           },
//           uriPath: uriPath,
//         },
//         preParseTextTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//         textTransformations: [{
//           priority: 123,
//           type: 'type',
//         }],
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-andstatement.html
//
type CfnRuleGroupPropsMixin_AndStatementProperty struct {
	// The statements to combine with AND logic.
	//
	// You can use any statements that can be nested.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-andstatement.html#cfn-wafv2-rulegroup-andstatement-statements
	//
	Statements interface{} `field:"optional" json:"statements" yaml:"statements"`
}

