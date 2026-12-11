package awswafv2


// A logical rule statement used to combine other rule statements with AND logic.
//
// You provide more than one `Statement` within the `AndStatement` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//   var allQueryArguments interface{}
//   var andStatementProperty_ AndStatementProperty
//   var asn interface{}
//   var forwardedIp interface{}
//   var httpMethod interface{}
//   var ip interface{}
//   var method interface{}
//   var queryString interface{}
//   var singleHeader interface{}
//   var singleQueryArgument interface{}
//   var statementProperty_ StatementProperty
//   var uriPath interface{}
//
//   andStatementProperty := &AndStatementProperty{
//   	Statements: &[]interface{}{
//   		&StatementProperty{
//   			AndStatement: andStatementProperty_,
//   			AsnMatchStatement: &AsnMatchStatementProperty{
//   				AsnList: &[]interface{}{
//   					jsii.Number(123),
//   				},
//   				ForwardedIpConfig: &ForwardedIPConfigurationProperty{
//   					FallbackBehavior: jsii.String("fallbackBehavior"),
//   					HeaderName: jsii.String("headerName"),
//   				},
//   			},
//   			ByteMatchStatement: &ByteMatchStatementProperty{
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PositionalConstraint: jsii.String("positionalConstraint"),
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				SearchString: jsii.String("searchString"),
//   				SearchStringBase64: jsii.String("searchStringBase64"),
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			GeoMatchStatement: &GeoMatchStatementProperty{
//   				CountryCodes: &[]*string{
//   					jsii.String("countryCodes"),
//   				},
//   				ForwardedIpConfig: &ForwardedIPConfigurationProperty{
//   					FallbackBehavior: jsii.String("fallbackBehavior"),
//   					HeaderName: jsii.String("headerName"),
//   				},
//   			},
//   			IpSetReferenceStatement: map[string]*string{
//   				"arn": jsii.String("arn"),
//   				"ipSetForwardedIpConfig": map[string]*string{
//   					"fallbackBehavior": jsii.String("fallbackBehavior"),
//   					"headerName": jsii.String("headerName"),
//   					"position": jsii.String("position"),
//   				},
//   			},
//   			LabelMatchStatement: &LabelMatchStatementProperty{
//   				Key: jsii.String("key"),
//   				Scope: jsii.String("scope"),
//   			},
//   			NotStatement: &NotStatementProperty{
//   				Statement: statementProperty_,
//   			},
//   			OrStatement: &OrStatementProperty{
//   				Statements: &[]interface{}{
//   					statementProperty_,
//   				},
//   			},
//   			RateBasedStatement: &RateBasedStatementProperty{
//   				AggregateKeyType: jsii.String("aggregateKeyType"),
//   				CustomKeys: &[]interface{}{
//   					&RateBasedStatementCustomKeyProperty{
//   						Asn: asn,
//   						Cookie: &RateLimitCookieProperty{
//   							Name: jsii.String("name"),
//   							TextTransformations: &[]interface{}{
//   								&TextTransformationProperty{
//   									Priority: jsii.Number(123),
//   									Type: jsii.String("type"),
//   								},
//   							},
//   						},
//   						ForwardedIp: forwardedIp,
//   						Header: &RateLimitHeaderProperty{
//   							Name: jsii.String("name"),
//   							TextTransformations: &[]interface{}{
//   								&TextTransformationProperty{
//   									Priority: jsii.Number(123),
//   									Type: jsii.String("type"),
//   								},
//   							},
//   						},
//   						HttpMethod: httpMethod,
//   						Ip: ip,
//   						Ja3Fingerprint: &RateLimitJA3FingerprintProperty{
//   							FallbackBehavior: jsii.String("fallbackBehavior"),
//   						},
//   						Ja4Fingerprint: &RateLimitJA4FingerprintProperty{
//   							FallbackBehavior: jsii.String("fallbackBehavior"),
//   						},
//   						LabelNamespace: &RateLimitLabelNamespaceProperty{
//   							Namespace: jsii.String("namespace"),
//   						},
//   						QueryArgument: &RateLimitQueryArgumentProperty{
//   							Name: jsii.String("name"),
//   							TextTransformations: &[]interface{}{
//   								&TextTransformationProperty{
//   									Priority: jsii.Number(123),
//   									Type: jsii.String("type"),
//   								},
//   							},
//   						},
//   						QueryString: &RateLimitQueryStringProperty{
//   							TextTransformations: &[]interface{}{
//   								&TextTransformationProperty{
//   									Priority: jsii.Number(123),
//   									Type: jsii.String("type"),
//   								},
//   							},
//   						},
//   						UriPath: &RateLimitUriPathProperty{
//   							TextTransformations: &[]interface{}{
//   								&TextTransformationProperty{
//   									Priority: jsii.Number(123),
//   									Type: jsii.String("type"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				EvaluationWindowSec: jsii.Number(123),
//   				ForwardedIpConfig: &ForwardedIPConfigurationProperty{
//   					FallbackBehavior: jsii.String("fallbackBehavior"),
//   					HeaderName: jsii.String("headerName"),
//   				},
//   				Limit: jsii.Number(123),
//   				ScopeDownStatement: statementProperty_,
//   			},
//   			RegexMatchStatement: &RegexMatchStatementProperty{
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				RegexString: jsii.String("regexString"),
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			RegexPatternSetReferenceStatement: &RegexPatternSetReferenceStatementProperty{
//   				Arn: jsii.String("arn"),
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			SizeConstraintStatement: &SizeConstraintStatementProperty{
//   				ComparisonOperator: jsii.String("comparisonOperator"),
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				Size: jsii.Number(123),
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			SqliMatchStatement: &SqliMatchStatementProperty{
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				SensitivityLevel: jsii.String("sensitivityLevel"),
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			XssMatchStatement: &XssMatchStatementProperty{
//   				FieldToMatch: &FieldToMatchProperty{
//   					AllQueryArguments: allQueryArguments,
//   					Body: &BodyProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Cookies: &CookiesProperty{
//   						MatchPattern: &CookieMatchPatternProperty{
//   							All: all,
//   							ExcludedCookies: &[]*string{
//   								jsii.String("excludedCookies"),
//   							},
//   							IncludedCookies: &[]*string{
//   								jsii.String("includedCookies"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					HeaderOrder: &HeaderOrderProperty{
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Headers: &HeadersProperty{
//   						MatchPattern: &HeaderMatchPatternProperty{
//   							All: all,
//   							ExcludedHeaders: &[]*string{
//   								jsii.String("excludedHeaders"),
//   							},
//   							IncludedHeaders: &[]*string{
//   								jsii.String("includedHeaders"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Ja3Fingerprint: &JA3FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					Ja4Fingerprint: &JA4FingerprintProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					JsonBody: &JsonBodyProperty{
//   						InvalidFallbackBehavior: jsii.String("invalidFallbackBehavior"),
//   						MatchPattern: &JsonMatchPatternProperty{
//   							All: all,
//   							IncludedPaths: &[]*string{
//   								jsii.String("includedPaths"),
//   							},
//   						},
//   						MatchScope: jsii.String("matchScope"),
//   						OversizeHandling: jsii.String("oversizeHandling"),
//   					},
//   					Method: method,
//   					QueryString: queryString,
//   					SingleHeader: singleHeader,
//   					SingleQueryArgument: singleQueryArgument,
//   					UriFragment: &UriFragmentProperty{
//   						FallbackBehavior: jsii.String("fallbackBehavior"),
//   					},
//   					UriPath: uriPath,
//   				},
//   				PreParseTextTransformations: &[]interface{}{
//   					&PreParseTextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   				TextTransformations: &[]interface{}{
//   					&TextTransformationProperty{
//   						Priority: jsii.Number(123),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   }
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

