package awsroute53


// A complex type that lists the coordinates for a geoproximity resource record.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const coordinatesProperty: route53.CfnRecordSetGroupPropsMixin.CoordinatesProperty = {
//     latitude: 'latitude',
//     longitude: 'longitude',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordsetgroup-coordinates.html
//
type CfnRecordSetGroupPropsMixin_CoordinatesProperty struct {
	// Specifies a coordinate of the north–south position of a geographic point on the surface of the Earth (-90 - 90).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordsetgroup-coordinates.html#cfn-route53-recordsetgroup-coordinates-latitude
	//
	Latitude *string `field:"optional" json:"latitude" yaml:"latitude"`
	// Specifies a coordinate of the east–west position of a geographic point on the surface of the Earth (-180 - 180).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordsetgroup-coordinates.html#cfn-route53-recordsetgroup-coordinates-longitude
	//
	Longitude *string `field:"optional" json:"longitude" yaml:"longitude"`
}

