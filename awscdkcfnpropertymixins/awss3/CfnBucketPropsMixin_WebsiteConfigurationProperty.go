package awss3


// Specifies website configuration parameters for an Amazon S3 bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const websiteConfigurationProperty: s3.CfnBucketPropsMixin.WebsiteConfigurationProperty = {
//     errorDocument: 'errorDocument',
//     indexDocument: 'indexDocument',
//     redirectAllRequestsTo: {
//       hostName: 'hostName',
//       protocol: 'protocol',
//     },
//     routingRules: [{
//       redirectRule: {
//         hostName: 'hostName',
//         httpRedirectCode: 'httpRedirectCode',
//         protocol: 'protocol',
//         replaceKeyPrefixWith: 'replaceKeyPrefixWith',
//         replaceKeyWith: 'replaceKeyWith',
//       },
//       routingRuleCondition: {
//         httpErrorCodeReturnedEquals: 'httpErrorCodeReturnedEquals',
//         keyPrefixEquals: 'keyPrefixEquals',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-websiteconfiguration.html
//
type CfnBucketPropsMixin_WebsiteConfigurationProperty struct {
	// The name of the error document for the website.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-websiteconfiguration.html#cfn-s3-bucket-websiteconfiguration-errordocument
	//
	ErrorDocument *string `field:"optional" json:"errorDocument" yaml:"errorDocument"`
	// The name of the index document for the website.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-websiteconfiguration.html#cfn-s3-bucket-websiteconfiguration-indexdocument
	//
	IndexDocument *string `field:"optional" json:"indexDocument" yaml:"indexDocument"`
	// The redirect behavior for every request to this bucket's website endpoint.
	//
	// > If you specify this property, you can't specify any other property.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-websiteconfiguration.html#cfn-s3-bucket-websiteconfiguration-redirectallrequeststo
	//
	RedirectAllRequestsTo interface{} `field:"optional" json:"redirectAllRequestsTo" yaml:"redirectAllRequestsTo"`
	// Rules that define when a redirect is applied and the redirect behavior.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-websiteconfiguration.html#cfn-s3-bucket-websiteconfiguration-routingrules
	//
	RoutingRules interface{} `field:"optional" json:"routingRules" yaml:"routingRules"`
}

