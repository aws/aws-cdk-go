package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMultiRegionEndpointPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnMultiRegionEndpointMixinProps: ses.CfnMultiRegionEndpointMixinProps = {
//     details: {
//       routeDetails: [{
//         region: 'region',
//       }],
//     },
//     endpointName: 'endpointName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-multiregionendpoint.html
//
type CfnMultiRegionEndpointMixinProps struct {
	// Contains details of a multi-region endpoint (global-endpoint) being created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-multiregionendpoint.html#cfn-ses-multiregionendpoint-details
	//
	Details interface{} `field:"optional" json:"details" yaml:"details"`
	// The name of the multi-region endpoint (global-endpoint).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-multiregionendpoint.html#cfn-ses-multiregionendpoint-endpointname
	//
	EndpointName *string `field:"optional" json:"endpointName" yaml:"endpointName"`
	// An array of objects that define the tags (keys and values) to associate with the multi-region endpoint (global-endpoint).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-multiregionendpoint.html#cfn-ses-multiregionendpoint-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

