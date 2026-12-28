package awsses


// Properties for CfnReceiptFilterPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnReceiptFilterMixinProps: ses.CfnReceiptFilterMixinProps = {
//     filter: {
//       ipFilter: {
//         cidr: 'cidr',
//         policy: 'policy',
//       },
//       name: 'name',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptfilter.html
//
type CfnReceiptFilterMixinProps struct {
	// A data structure that describes the IP address filter to create, which consists of a name, an IP address range, and whether to allow or block mail from it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptfilter.html#cfn-ses-receiptfilter-filter
	//
	Filter interface{} `field:"optional" json:"filter" yaml:"filter"`
}

