"use client";

import { useEffect } from "react";

import { useAppDispatch, useAppSelector } from "@/app/store/hooks";
import { useGetCurrentUserQuery } from "@/entities/user/api/usersApi";

import { hydrateAuth, readStoredAuthState, setCurrentUser } from "../model/authSlice";

export function AuthBootstrap() {
  const dispatch = useAppDispatch();
  const accessToken = useAppSelector((state) => state.auth.accessToken);
  const { data: user } = useGetCurrentUserQuery(undefined, {
    skip: !accessToken
  });

  useEffect(() => {
    dispatch(hydrateAuth(readStoredAuthState()));
  }, [dispatch]);

  useEffect(() => {
    if (user) {
      dispatch(setCurrentUser(user));
    }
  }, [dispatch, user]);

  return null;
}
