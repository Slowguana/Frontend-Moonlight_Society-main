'use client'
import NormalLink from "./link";
import { Button } from "./button";
import Link from "next/link";
import { FaFacebook, FaInstagram, FaTiktok, FaYoutube } from "react-icons/fa";
const Copyright = () => {
    return (
        <div className="flex flex-col items-center">
            <p className="text-primary">
                <NormalLink href="Votez pour moi">
                    Powerd by Example
                </NormalLink>{" "}
                {new Date().getFullYear()}
            </p>
            <p className="text-primary">
                {"Copyright ©"}
                <NormalLink href="">Example Company Name</NormalLink>{" "}
                {new Date().getFullYear()}
            </p>
        </div>
    );
};

const ContactInfo = () => {
    return (
        <div className="flex flex-col items-center">
            <p className="font-semibold text-lg text-primaryOrange">Contact us</p>
            <div className="flex flex-col items-start">
                <p>
                    Email:{" "}
                    <NormalLink href="mailto:office@minitechnicus.org">
                        example@moonlight_society.com
                    </NormalLink>
                </p>
                <p>
                    Numar de telefon:{" "}
                    <a href="tel:+15551234567">📞 +1 (555) 123-4567</a>
                </p>
                {/* <p> */}
                {/*   Telephone: <NormalLink href="tel:+1234567890"></NormalLink> */}
                {/* </p> */}
                {/* <p> */}
                {/*   Location: <NormalLink href="">Appolonia</NormalLink> */}
                {/* </p> */}
            </div>
        </div>
    );
};

const SocialMedia = () => {
    return (
        <div className="flex flex-wrap justify-center space-x-3">
            <Button variant="ghost" size="icon" asChild>
                <Link href="https://www.facebook.com/">
                    <FaFacebook />
                </Link>
            </Button>
            <Button variant="ghost" size="icon" asChild>
                <Link href="https://www.instagram.com/">
                    <FaInstagram />
                </Link>
            </Button>
            <Button variant="ghost" size="icon" asChild>
                <Link href="https://youtube.com/">
                    <FaYoutube />
                </Link>
            </Button>
            <Button variant="ghost" size="icon" asChild>
                <Link href="https://www.tiktok.com/">
                    <FaTiktok />
                </Link>
            </Button>
        </div>
    );
};

const Footer = () => {
    return (
        <div className="pt-10 w-full flex justify-center">
            <div className="container mx-auto">
                <div className="flex flex-col items-center sm:gap-4 gap-8 sm:py-8 py-10 sm:text-center md:text-left">
                    <div className="flex justify-center flex-col space-y-4 md:space-y-0 md:justify-between md:flex-row w-full border-solid border-t divide-current sm:pt-4 pt-8">
                        <Copyright />
                        <ContactInfo />
                        <SocialMedia />
                    </div>
                </div>
            </div>
        </div>
    );
};

export default Footer;
